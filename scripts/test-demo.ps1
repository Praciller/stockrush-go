# Exercise native exit codes without a database or load generator.
$ErrorActionPreference = 'Stop'
$originalPath = $env:PATH
$originalLocation = Get-Location
$originalDatabase = $env:DATABASE_URL
$temp = New-Item -ItemType Directory -Path (Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid()))
try {
    $env:PATH = "$temp;$originalPath"
    foreach ($case in @(
        @{ docker = 7; go = 0; calls = 'docker'; error = 'Docker Compose startup failed with exit code 7' }
        @{ docker = 0; go = 9; calls = 'docker,go'; error = 'Demo load generation failed with exit code 9' }
        @{ docker = 0; go = 0; calls = 'docker,go'; error = '' }
    )) {
        foreach ($name in 'docker', 'go') {
            $stub = @('@echo off', ('echo {0}>>"%~dp0calls.txt"' -f $name), "exit /b $($case[$name])")
            Set-Content -Path "$temp\$name.cmd" -Value $stub -Encoding ascii
            if ((Get-Command $name).Source -ne "$temp\$name.cmd") { throw "Unexpected $name resolution" }
        }
        Clear-Content "$temp\calls.txt" -ErrorAction SilentlyContinue
        $message = ''
        try { & "$PSScriptRoot\tasks.ps1" demo } catch { $message = $_.Exception.Message }
        $calls = (Get-Content "$temp\calls.txt") -join ','
        if ($message -ne $case.error -or $calls -ne $case.calls) {
            throw "Unexpected result for $calls / $message"
        }
        Write-Output "PASS docker=$($case.docker) go=$($case.go)"
    }
} finally {
    Set-Location $originalLocation
    $env:PATH = $originalPath
    $env:DATABASE_URL = $originalDatabase
    Remove-Item -LiteralPath $temp.FullName -Recurse -Force
}