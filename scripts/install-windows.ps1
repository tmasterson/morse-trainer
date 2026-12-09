param(
    [string]$Version = 'latest'
)

$ErrorActionPreference = 'Stop'

$repository = 'tmasterson/morse-trainer'
$installDirectory = Join-Path $env:LOCALAPPDATA 'MorseTrainer'
$archiveName = 'morse-trainer-windows-amd64.zip'

if (-not [Environment]::Is64BitOperatingSystem) {
    throw 'Only 64-bit Windows is currently packaged.'
}

if ($Version -eq 'latest') {
    $downloadUrl = "https://github.com/$repository/releases/latest/download/$archiveName"
} else {
    $downloadUrl = "https://github.com/$repository/releases/download/$Version/$archiveName"
}

$temporaryDirectory = Join-Path ([System.IO.Path]::GetTempPath()) "morse-trainer-$([Guid]::NewGuid())"
$archivePath = Join-Path $temporaryDirectory $archiveName

try {
    New-Item -ItemType Directory -Path $temporaryDirectory -Force | Out-Null
    Write-Host "Downloading Morse Trainer ($Version)..."
    Invoke-WebRequest -Uri $downloadUrl -OutFile $archivePath

    if (Test-Path $installDirectory) {
        Remove-Item -Path $installDirectory -Recurse -Force
    }
    New-Item -ItemType Directory -Path $installDirectory -Force | Out-Null
    Expand-Archive -Path $archivePath -DestinationPath $installDirectory -Force

    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    $pathEntries = @()
    if ($userPath) {
        $pathEntries = $userPath -split ';' | Where-Object { $_ }
    }
    if ($pathEntries -notcontains $installDirectory) {
        [Environment]::SetEnvironmentVariable(
            'Path',
            (($pathEntries + $installDirectory) -join ';'),
            'User'
        )
    }

    Write-Host "Installed Morse Trainer to $installDirectory\morse-trainer.exe"
    Write-Host 'Open a new terminal before running: morse-trainer'
} finally {
    if (Test-Path $temporaryDirectory) {
        Remove-Item -Path $temporaryDirectory -Recurse -Force
    }
}
