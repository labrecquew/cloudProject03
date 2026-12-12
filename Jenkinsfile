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
                checkout scm
                script {
                    if (isUnix()) {
                        sh "date -u '+%Y-%m-%dT%H:%M:%SZ' && git rev-parse HEAD && go version"
                    } else {
                        bat '@echo off\r\npowershell -NoProfile -Command "[DateTimeOffset]::Now.ToString()" || exit /b 1\r\ngit rev-parse HEAD || exit /b 1\r\ngo version'
                    }
                }
            }
        }
        stage('Baseline tests and build') {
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
    }
}
