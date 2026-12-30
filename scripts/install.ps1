# Installs MOSAIC for the current user on Windows, or updates it:
#
#   irm https://raw.githubusercontent.com/bernardofernandezz/mosaic/main/scripts/install.ps1 | iex
#
# It downloads one program and its checksum from the GitHub release, compares them, moves the
# program to %LOCALAPPDATA%\Programs\mosaic, and adds that directory to the PATH of your user. It
# changes nothing else, needs no Administrator and stops no process.
#
#   $env:MOSAIC_VERSION      the release to install, for example v0.0.1. Without it, the latest one
#   $env:MOSAIC_INSTALL_DIR  another directory for the program. PATH then stays as it is
#
# Everything is in a function that the last line calls, so that a download that breaks off runs
# nothing. Errors are thrown, because "exit" would close the window of the user.
#
# Windows PowerShell 5.1 reads this file as ANSI, so it is ASCII only.

function Install-Mosaic {
  $ErrorActionPreference = 'Stop'
  $ProgressPreference = 'SilentlyContinue' # the progress bar of 5.1 makes a download many times slower

  # Only the tests set this one.
  $releases = $env:MOSAIC_RELEASES_URL
  if (-not $releases) { $releases = 'https://github.com/bernardofernandezz/mosaic/releases' }

  if ($env:OS -ne 'Windows_NT') { throw 'mosaic: this script is for Windows. For Linux and WSL2 there is install.sh' }
  # The variable of this process would name the processor that Windows emulates for it.
  $processor = (Get-ItemProperty 'HKLM:\SYSTEM\CurrentControlSet\Control\Session Manager\Environment').PROCESSOR_ARCHITECTURE
  switch ($processor) {
    'AMD64' { $arch = 'amd64' }
    'ARM64' { $arch = 'arm64' }
    default { throw "mosaic: there is no MOSAIC for this processor ($processor), only for x86-64 and ARM64" }
  }

  $version = $env:MOSAIC_VERSION
  if (-not $version) {
    # This page redirects to the latest release, whose address ends in its tag.
    $request = [Net.WebRequest]::Create("$releases/latest")
    $request.AllowAutoRedirect = $false
    try {
      $response = $request.GetResponse()
      $latest = $response.Headers['Location']
      $response.Close()
    } catch {
      throw "mosaic: cannot reach ${releases}: $($_.Exception.GetBaseException().Message)"
    }
    if ($latest -notmatch '/tag/(v[^/]+)$') {
      throw "mosaic: cannot find the latest release. Choose one from $releases with `$env:MOSAIC_VERSION"
    }
    $version = $Matches[1]
  }
  $tag = 'v' + ($version -replace '^v', '')
  if ($tag -notmatch '^[0-9A-Za-z.-]+$') { throw "mosaic: `"$version`" is not a version" }

  $file = "mosaic-$tag-windows-$arch.exe"
  try {
    $sums = Invoke-RestMethod -UseBasicParsing "$releases/download/$tag/SHA256SUMS-$tag"
  } catch {
    throw "mosaic: cannot read the checksums of $tag. Is it one of the versions in ${releases}? $($_.Exception.Message)"
  }
  if ($sums -notmatch "(?m)^([0-9a-f]{64})  $([regex]::Escape($file))\r?$") {
    throw "mosaic: release $tag has no program for Windows on $arch. Look for a newer one in $releases"
  }
  $want = $Matches[1]

  $directory = $env:MOSAIC_INSTALL_DIR
  if (-not $directory) { $directory = Join-Path $env:LOCALAPPDATA 'Programs\mosaic' }
  # .NET does not know the current directory of PowerShell.
  $directory = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($directory)
  [void][IO.Directory]::CreateDirectory($directory)
  $program = Join-Path $directory 'mosaic.exe'
  # In the same directory, because only a move inside one volume is atomic.
  $temporary = Join-Path $directory ".mosaic-$([guid]::NewGuid()).tmp"
  try {
    Write-Host "Downloading $file"
    try {
      Invoke-WebRequest -UseBasicParsing "$releases/download/$tag/$file" -OutFile $temporary
    } catch {
      throw "mosaic: the download failed. Nothing was installed. $($_.Exception.Message)"
    }
    if ((Get-FileHash -Algorithm SHA256 -LiteralPath $temporary).Hash -ne $want) {
      throw "mosaic: the checksum of $file is wrong. Nothing was installed"
    }
    try {
      if ([IO.File]::Exists($program)) {
        # Some versions of Windows replace a program that is running and leave the old one behind
        # under another name. Opening it for writing fails on all of them.
        [IO.File]::Open($program, 'Open', 'Write', 'None').Close()
        [IO.File]::Replace($temporary, $program, [NullString]::Value)
      } else {
        [IO.File]::Move($temporary, $program)
      }
    } catch {
      throw ("mosaic: cannot replace $program. Nothing was changed. If the daemon or another mosaic command is running, " +
        "it holds the file: run `"mosaic daemon stop`", then this script again. Agents are not affected. " +
        $_.Exception.GetBaseException().Message)
    }
  } finally {
    [IO.File]::Delete($temporary)
  }
  Write-Host "Installed MOSAIC $tag as $program"

  if (($env:Path -split ';') -contains $directory) { return }
  if ($env:MOSAIC_INSTALL_DIR) {
    Write-Host "This directory is not in your PATH: $directory"
    return
  }
  # Not [Environment]::SetEnvironmentVariable, which would replace every %NAME% in PATH by its value.
  $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
  try {
    $path = [string]$key.GetValue('Path', '', 'DoNotExpandEnvironmentNames')
    if (([Environment]::ExpandEnvironmentVariables($path) -split ';') -notcontains $directory) {
      $key.SetValue('Path', (@($path.TrimEnd(';'), $directory) -ne '' -join ';'), 'ExpandString')
      # Removing a variable that does not exist changes nothing, but tells Windows to read PATH again.
      [Environment]::SetEnvironmentVariable('MOSAIC_INSTALLER', [NullString]::Value, 'User')
      Write-Host "Added $directory to the PATH of your user"
    }
  } finally {
    $key.Close()
  }
  $env:Path += ";$directory"
}

Install-Mosaic
