# Downloads the mrydex-ai binary from its GitHub release, verifies it against its SHA-256 and leaves it in
# ~\.mrydex-ai\bin. It installs nothing else: at the end it prints the command that installs the skills.
#
#   irm https://raw.githubusercontent.com/MRydex/mrydex-ai/main/install.ps1 | iex
#
# $env:MRYDEX_AI_VERSION picks a version (without the "v"); without it, the latest release.
# Works on Windows PowerShell 5.1 and PowerShell 7. ASCII only: PowerShell 5.1 reads a script without a BOM as ANSI
# and would garble any non-ASCII character in the messages.
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

$name = 'mrydex-ai'
$releases = if ($env:MRYDEX_AI_RELEASE_URL) { $env:MRYDEX_AI_RELEASE_URL.TrimEnd('/') } else { "https://github.com/MRydex/$name/releases/download" }
$versionUrl = if ($env:MRYDEX_AI_VERSION_URL) { $env:MRYDEX_AI_VERSION_URL } else { "https://github.com/MRydex/$name/releases/latest/download/package.json" }
$stateDir = if ($env:MRYDEX_AI_HOME) { $env:MRYDEX_AI_HOME } else { Join-Path $HOME '.mrydex-ai' }
$binDir = Join-Path $stateDir 'bin'

# PROCESSOR_ARCHITEW6432: a 32-bit PowerShell on a 64-bit Windows
$machine = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
$arch = switch ($machine) {
    'AMD64' { 'amd64' }
    'ARM64' { 'arm64' }
    default { throw "${name}: no binary for $machine" }
}

# Fetches a URL into a file. A release copied to a folder (file://) is copied: PowerShell 7 does not download it
function Save-Url([string]$Uri, [string]$OutFile) {
    $parsed = [Uri]$Uri
    if ($parsed.IsFile) {
        Copy-Item -LiteralPath $parsed.LocalPath -Destination $OutFile -Force
    } else {
        Invoke-WebRequest -UseBasicParsing -Uri $Uri -OutFile $OutFile
    }
}

$version = $env:MRYDEX_AI_VERSION
if (-not $version) {
    # The package.json of the latest release arrives as a binary file: it is read as text, not as an object
    if (([Uri]$versionUrl).IsFile) {
        $body = [IO.File]::ReadAllText(([Uri]$versionUrl).LocalPath)
    } else {
        $body = (Invoke-WebRequest -UseBasicParsing -Uri $versionUrl).Content
        if ($body -is [byte[]]) { $body = [Text.Encoding]::UTF8.GetString($body) }
    }
    $version = if ($body -match '"version"\s*:\s*"(\d+\.\d+\.\d+)"') { $Matches[1] } else { '' }
}
# The value comes from the network or the environment and ends up in a URL and in the terminal: a version number only
if ($version -notmatch '^\d+\.\d+\.\d+$') {
    throw "${name}: invalid version: '$version'"
}

$asset = "${name}_${version}_windows_${arch}.exe"
$work = Join-Path ([IO.Path]::GetTempPath()) ("$name-" + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $work | Out-Null
try {
    $download = Join-Path $work $asset
    $sums = Join-Path $work 'checksums.txt'
    Save-Url "$releases/v$version/$asset" $download
    Save-Url "$releases/v$version/checksums.txt" $sums

    $expected = $null
    foreach ($line in Get-Content -LiteralPath $sums) {
        $fields = $line.Trim() -split '\s+'
        if ($fields.Count -eq 2 -and $fields[1].TrimStart('*') -eq $asset) {
            $expected = $fields[0]
            break
        }
    }
    if (-not $expected) {
        throw "${name}: checksums.txt does not include $asset"
    }
    # With .NET and not with Get-FileHash: if another program starts Windows PowerShell from PowerShell 7, it inherits its
    # PSModulePath and that cmdlet is missing
    $sha = [System.Security.Cryptography.SHA256]::Create()
    $stream = [System.IO.File]::OpenRead($download)
    try {
        $actual = [System.BitConverter]::ToString($sha.ComputeHash($stream)).Replace('-', '')
    } finally {
        $stream.Dispose()
        $sha.Dispose()
    }
    if ($actual -ne $expected) {
        throw "${name}: the downloaded binary does not match its published SHA-256: not installed"
    }

    New-Item -ItemType Directory -Force -Path $binDir | Out-Null
    $dest = Join-Path $binDir "$name.exe"
    # A running .exe cannot be overwritten, but it can be renamed: the previous one stays as .old
    if (Test-Path -LiteralPath $dest) {
        Remove-Item -LiteralPath "$dest.old" -Force -ErrorAction SilentlyContinue
        Move-Item -LiteralPath $dest -Destination "$dest.old" -Force
    }
    Copy-Item -LiteralPath $download -Destination $dest
}
finally {
    Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue
}

$shown = $null
try { $shown = & $dest --version } catch { $shown = $null }
if ($shown -ne "v$version") {
    # Seen with a corporate antivirus: it stops and deletes a freshly downloaded executable it does not know yet
    if (Test-Path -LiteralPath "$dest.old") {
        Remove-Item -LiteralPath $dest -Force -ErrorAction SilentlyContinue
        Move-Item -LiteralPath "$dest.old" -Destination $dest -Force
    }
    throw "${name}: the binary is at $dest but does not run (did the antivirus stop it?). With Go installed it can be built on this machine: go install github.com/MRydex/$name/cmd/$name@main"
}

Write-Host "$name v$version at $dest"
Write-Host "Install the skills: & `"$dest`" install"
if (($env:PATH -split ';') -notcontains $binDir) {
    Write-Host "To type just `"$name`", add $binDir to PATH."
}
