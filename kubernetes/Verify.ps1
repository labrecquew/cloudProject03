param(
    [ValidateSet('fixture', 'live')]
    [string]$Mode = 'fixture',
    [string]$ImageArchive,
    [string]$ModelPath = (Join-Path $HOME 'Downloads\qwen2.5-0.5b-instruct-q4_k_m.gguf')
)

$ErrorActionPreference = 'Stop'
$context = 'docker-desktop'
$resolvedArchive = if ($ImageArchive) { (Resolve-Path -LiteralPath $ImageArchive).Path }
$namespace = 'cloudproject03-' + $Mode + '-' + [guid]::NewGuid().ToString('N').Substring(0, 8)
$evidence = Join-Path (Split-Path $PSScriptRoot -Parent) "submission\$namespace"

function Invoke-Kube {
    $payload = @($input)
    if ($payload.Count -gt 0) {
        $payload | & kubectl --context $context @args
    } else {
        & kubectl --context $context @args
    }
    if ($LASTEXITCODE -ne 0) { throw "kubectl $($args -join ' ') failed with exit code $LASTEXITCODE" }
}

function Invoke-Docker {
    & docker @args
    if ($LASTEXITCODE -ne 0) { throw "docker failed with exit code $LASTEXITCODE" }
}

Push-Location (Split-Path $PSScriptRoot -Parent)
try {
    Invoke-Kube get nodes
    [void](New-Item -ItemType Directory -Path $evidence -Force)
    if (Test-Path -LiteralPath .git) { git rev-parse HEAD | Set-Content (Join-Path $evidence "revision.txt") }
    $provider = if ($Mode -eq 'fixture') { 'cloudproject03-fixture:j4' } else { 'cloudproject03-model:j4' }
    if ($resolvedArchive) {
        Invoke-Docker load -i $resolvedArchive
    } else {
        Invoke-Docker build --progress=plain --target app -t cloudproject03:j4 .
        if ($Mode -eq 'fixture') {
            Invoke-Docker build --progress=plain --target fixture -t $provider .
        } else {
            if (!(Test-Path -LiteralPath $ModelPath -PathType Leaf)) {
                throw "Model weights not found at $ModelPath"
            }
            $weights = Join-Path $evidence 'model-weights'
            [void](New-Item -ItemType Directory -Path $weights)
            $copy = Join-Path $weights 'qwen2.5-0.5b-instruct-q4_k_m.gguf'
            Copy-Item -LiteralPath $ModelPath -Destination $copy
            try {
                Invoke-Docker build --build-context "model_weights=$weights" -f kubernetes/Dockerfile.model -t $provider .
            } finally {
                Remove-Item -LiteralPath $copy
            }
        }
        $resolvedArchive = Join-Path $evidence 'cloudproject03-images.tar'
        Invoke-Docker save -o $resolvedArchive cloudproject03:j4 $provider
    }

    $imageInfo = Invoke-Docker image inspect --format '{{.Id}} {{.Size}} {{.Os}}/{{.Architecture}} {{json .RepoTags}}' cloudproject03:j4 $provider
    $imageInfo | Tee-Object -FilePath (Join-Path $evidence 'images.txt')

    Invoke-Kube create namespace $namespace
    Invoke-Kube -n $namespace apply -f kubernetes/cache.yaml
    if ($Mode -eq 'fixture') {
        Invoke-Kube -n $namespace create configmap questions --from-file=questions.jsonl=testdata/kubernetes-smoke.jsonl --from-literal=fixture-url=http://model:8081
    } else {
        Invoke-Kube -n $namespace create configmap questions --from-file=questions.jsonl=testdata/kubernetes-live.jsonl
        $key = Read-Host 'NewsAPI key' -AsSecureString
        try {
            $keyText = [System.Net.NetworkCredential]::new('', $key).Password
            if ([string]::IsNullOrWhiteSpace($keyText)) { throw 'A NewsAPI key is required for live mode' }
            @{
                apiVersion = 'v1'
                kind = 'Secret'
                metadata = @{name = 'news-credentials'}
                stringData = @{NEWS_API_KEY = $keyText}
            } | ConvertTo-Json -Compress | Invoke-Kube -n $namespace create -f -
        } finally {
            Remove-Variable -Name keyText -ErrorAction SilentlyContinue
            $key.Dispose()
        }
    }
    Invoke-Kube -n $namespace apply -f "kubernetes/$Mode.yaml"
    Invoke-Kube -n $namespace rollout status deployment/model --timeout=240s

    $job = Get-Content -LiteralPath kubernetes/job.yaml -Raw
    $headers = if ($Mode -eq 'fixture') { 6 } else { 1 }
    foreach ($pass in @('cold', 'warm')) {
        $name = "news-$pass"
        $job.Replace('name: news-batch', "name: $name") | Invoke-Kube -n $namespace create -f -
        try {
            Invoke-Kube -n $namespace wait --for=condition=complete "job/$name" --timeout=260s
        } finally {
            $logs = Invoke-Kube -n $namespace logs "job/$name"
            $logs | Tee-Object -FilePath (Join-Path $evidence "$pass.txt")
        }
        if ($pass -eq 'cold') {
            $expected = 'Returned: [1-9][0-9]* \| Source: API \| API calls: [1-9][0-9]*'
        } else {
            $expected = 'Returned: [1-9][0-9]* \| Source: Database \| API calls: 0\b'
        }
        if (@($logs -match $expected).Count -ne $headers) {
            throw "Unexpected $pass results. Check $evidence"
        }
    }
    Invoke-Kube -n $namespace get 'jobs,pods,pvc' -o wide | Tee-Object -FilePath (Join-Path $evidence 'resources.txt')
    Invoke-Kube -n $namespace get jobs -o 'custom-columns=NAME:.metadata.name,STARTED:.status.startTime,COMPLETED:.status.completionTime,SUCCEEDED:.status.succeeded' | Tee-Object -FilePath (Join-Path $evidence 'job-times.txt')
    Get-FileHash -Algorithm SHA256 -LiteralPath $resolvedArchive |
        Select-Object -ExpandProperty Hash | Set-Content (Join-Path $evidence 'image-archive-sha256.txt')
    "Kubernetes $Mode verification passed. Evidence: $evidence"
} finally {
    Pop-Location
}
