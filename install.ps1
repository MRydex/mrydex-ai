# Baja el binario de mrydex-ai de su release de GitHub, lo verifica contra su SHA-256 y lo deja en
# ~\.mrydex-ai\bin. No instala nada mas: al final dice el comando para instalar las skills.
#
#   irm https://raw.githubusercontent.com/MRydex/mrydex-ai/main/install.ps1 | iex
#
# $env:MRYDEX_AI_VERSION elige una version (sin la "v"); sin ella, la del ultimo release.
# Vale para Windows PowerShell 5.1 y PowerShell 7. Solo ASCII: PowerShell 5.1 lee un script sin BOM como ANSI y
# mostraria mal los acentos de los mensajes.
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

$name = 'mrydex-ai'
$releases = if ($env:MRYDEX_AI_RELEASE_URL) { $env:MRYDEX_AI_RELEASE_URL.TrimEnd('/') } else { "https://github.com/MRydex/$name/releases/download" }
$versionUrl = if ($env:MRYDEX_AI_VERSION_URL) { $env:MRYDEX_AI_VERSION_URL } else { "https://github.com/MRydex/$name/releases/latest/download/package.json" }
$stateDir = if ($env:MRYDEX_AI_HOME) { $env:MRYDEX_AI_HOME } else { Join-Path $HOME '.mrydex-ai' }
$binDir = Join-Path $stateDir 'bin'

# PROCESSOR_ARCHITEW6432: un PowerShell de 32 bits en un Windows de 64
$machine = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
$arch = switch ($machine) {
    'AMD64' { 'amd64' }
    'ARM64' { 'arm64' }
    default { throw "${name}: no hay binario para $machine" }
}

# Trae una URL a un archivo. Un release copiado a una carpeta (file://) se copia: PowerShell 7 no lo baja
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
    # El package.json del ultimo release llega como archivo binario: se lee como texto, no como objeto
    if (([Uri]$versionUrl).IsFile) {
        $body = [IO.File]::ReadAllText(([Uri]$versionUrl).LocalPath)
    } else {
        $body = (Invoke-WebRequest -UseBasicParsing -Uri $versionUrl).Content
        if ($body -is [byte[]]) { $body = [Text.Encoding]::UTF8.GetString($body) }
    }
    $version = if ($body -match '"version"\s*:\s*"(\d+\.\d+\.\d+)"') { $Matches[1] } else { '' }
}
# El valor viene de la red o del entorno y termina en una URL y en la terminal: solo un numero de version
if ($version -notmatch '^\d+\.\d+\.\d+$') {
    throw "${name}: version invalida: '$version'"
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
        throw "${name}: checksums.txt no trae $asset"
    }
    # Con .NET y no con Get-FileHash: si otro programa lanza Windows PowerShell desde PowerShell 7, hereda su
    # PSModulePath y ese cmdlet no aparece
    $sha = [System.Security.Cryptography.SHA256]::Create()
    $stream = [System.IO.File]::OpenRead($download)
    try {
        $actual = [System.BitConverter]::ToString($sha.ComputeHash($stream)).Replace('-', '')
    } finally {
        $stream.Dispose()
        $sha.Dispose()
    }
    if ($actual -ne $expected) {
        throw "${name}: el binario descargado no coincide con su SHA-256 publicado: no se instalo"
    }

    New-Item -ItemType Directory -Force -Path $binDir | Out-Null
    $dest = Join-Path $binDir "$name.exe"
    # Un .exe que esta corriendo no se puede pisar, pero si renombrar: el anterior queda como .old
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
    # Visto con un antivirus corporativo: frena y borra un ejecutable recien bajado que todavia no conoce
    if (Test-Path -LiteralPath "$dest.old") {
        Remove-Item -LiteralPath $dest -Force -ErrorAction SilentlyContinue
        Move-Item -LiteralPath "$dest.old" -Destination $dest -Force
    }
    throw "${name}: el binario quedo en $dest pero no corre (lo freno el antivirus?). Con Go instalado se puede compilar en la maquina: go install github.com/MRydex/$name/cmd/$name@main"
}

Write-Host "$name v$version en $dest"
Write-Host "Instalar las skills: & `"$dest`" install"
if (($env:PATH -split ';') -notcontains $binDir) {
    Write-Host "Para escribir `"$name`" a secas, suma $binDir al PATH."
}
