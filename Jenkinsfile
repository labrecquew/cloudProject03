def reportCommitStatus(String state) {
    withCredentials([string(credentialsId: 'github-project3-status', variable: 'PROJECT3_STATUS_TOKEN')]) {
        if (isUnix()) {
            sh "go run ./ci/commitstatus ${state}"
        } else {
            bat "@echo off\r\ngo run ./ci/commitstatus ${state}"
        }
    }
}

pipeline {
    agent any
    options {
        disableConcurrentBuilds()
        skipDefaultCheckout()
    }
    triggers { pollSCM('H/2 * * * *') }
    stages {
        stage('Checkout') {
            steps {
                script {
                    def revision = checkout scm
                    env.PROJECT3_COMMIT = revision.GIT_COMMIT
                    if (isUnix()) {
                        sh "date -u '+%Y-%m-%dT%H:%M:%SZ' && git rev-parse HEAD && go version"
                    } else {
                        bat '@echo off\r\npowershell -NoProfile -Command "[DateTimeOffset]::Now.ToString()" || exit /b 1\r\ngit rev-parse HEAD || exit /b 1\r\ngo version'
                    }
                    reportCommitStatus('pending')
                }
            }
        }
        stage('Test and build') {
            steps {
                script {
                    if (isUnix()) {
                        sh 'go test -count=1 -v ./... && go vet ./... && mkdir -p bin && go build -o bin/cloudproject03 .'
                    } else {
                        bat '@echo off\r\ngo test -count=1 -v ./... || exit /b 1\r\ngo vet ./... || exit /b 1\r\nif not exist bin mkdir bin\r\ngo build -o bin\\cloudproject03.exe .'
                    }
                }
            }
        }
    }
    post {
        success { archiveArtifacts artifacts: 'bin/cloudproject03*', fingerprint: true }
        cleanup {
            script {
                if (env.PROJECT3_COMMIT) {
                    def state = [SUCCESS: 'success', FAILURE: 'failure'].get(currentBuild.currentResult, 'error')
                    reportCommitStatus(state)
                }
            }
        }
    }
}
