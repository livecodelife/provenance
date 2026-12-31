# Installs the provenance CLI on Windows.
#
#   irm https://raw.githubusercontent.com/livecodelife/provenance/main/install.ps1 | iex
#
# The Windows counterpart of install.sh, with the same environment variables:
#
#   PROVENANCE_VERSION=<x.y.z>   install that release instead of the latest
#   PROVENANCE_BIN_DIR=<dir>     install there instead of
#                                %LOCALAPPDATA%\Programs\provenance\bin
#   PROVENANCE_REF=<ref>         build that commit, branch or tag with `go install`
#   PROVENANCE_RELEASES_URL=<u>  where releases are served (for tests and mirrors)
#
# It downloads provenance_<version>_windows_<arch>.zip and checksums.txt from the
# release, refuses an archive whose SHA-256 is not the one checksums.txt lists,
# and copies provenance.exe into the bin directory. It writes nowhere else and
# never edits PATH: it prints how to add the directory when it is missing.
#
# Runs on Windows PowerShell 5.1 and PowerShell 7.
#
# provenance runs spec commands through sh. On Windows that is the sh of Git
# for Windows, which provenance finds by itself: install Git for Windows
# (https://git-scm.com/download/win) if it is not already there.
#
# The body runs in its own scope (& { ... }), so piping it to iex leaves the
# caller's session settings (StrictMode, ErrorActionPreference) untouched.

& {
    $ErrorActionPreference = 'Stop'
    Set-StrictMode -Version 2.0

    $DefaultRef = '3773a30546addc0811cb9d547d5ee99c15c0f970'
    $Module = 'github.com/livecodelife/provenance/cmd/provenance'
    $Releases = if ($env:PROVENANCE_RELEASES_URL) { $env:PROVENANCE_RELEASES_URL.TrimEnd('/') } else { 'https://github.com/livecodelife/provenance/releases' }

    # throw, not exit: under `irm | iex` an exit would close the caller's window.
    function Fail([string]$msg) {
        throw "provenance install: $msg"
    }

    # Windows PowerShell 5.1 does not offer TLS 1.2 by default on older systems.
    try {
        [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
    } catch { }

    function Get-Arch {
        $a = $env:PROCESSOR_ARCHITEW6432
        if (-not $a) { $a = $env:PROCESSOR_ARCHITECTURE }
        switch ($a) {
            'AMD64' { return 'amd64' }
            'ARM64' { return 'arm64' }
            default { return $null }
        }
    }

    function Get-LatestVersion {
        # /releases/latest redirects to /releases/tag/v<version>.
        try {
            $r = Invoke-WebRequest -Uri "$Releases/latest" -UseBasicParsing -Method Head
        } catch {
            return $null
        }
        $uri = $null
        if ($r.BaseResponse.PSObject.Properties['ResponseUri']) {
            $uri = $r.BaseResponse.ResponseUri.AbsoluteUri          # Windows PowerShell 5.1
        } elseif ($r.BaseResponse.PSObject.Properties['RequestMessage']) {
            $uri = $r.BaseResponse.RequestMessage.RequestUri.AbsoluteUri  # PowerShell 7
        }
        if ($uri -and $uri -match '/v(\d+\.\d+\.\d+[^/]*)$') { return $Matches[1] }
        return $null
    }

    function Install-Release([string]$version, [string]$bindir) {
        $arch = Get-Arch
        if (-not $arch) {
            Write-Host "No prebuilt provenance for $env:PROCESSOR_ARCHITECTURE."
            return $false
        }
        if (-not $version) {
            $version = Get-LatestVersion
            if (-not $version) {
                Write-Host 'No release of provenance has been published yet.'
                return $false
            }
        }
        $name = "provenance_${version}_windows_${arch}.zip"
        $base = "$Releases/download/v$version"
        $work = Join-Path ([IO.Path]::GetTempPath()) ("provenance-install-" + [Guid]::NewGuid().ToString('N'))
        New-Item -ItemType Directory -Path $work | Out-Null
        try {
            Write-Host "Downloading provenance $version for windows/$arch"
            try {
                Invoke-WebRequest -Uri "$base/$name" -OutFile (Join-Path $work $name) -UseBasicParsing
            } catch {
                Write-Host "Could not download $base/$name."
                return $false
            }
            try {
                Invoke-WebRequest -Uri "$base/checksums.txt" -OutFile (Join-Path $work 'checksums.txt') -UseBasicParsing
            } catch {
                Write-Host "Could not download $base/checksums.txt."
                return $false
            }
            $want = $null
            foreach ($line in Get-Content (Join-Path $work 'checksums.txt')) {
                $parts = $line -split '\s+', 2
                if ($parts.Count -eq 2 -and $parts[1].Trim() -eq $name) { $want = $parts[0].ToLowerInvariant() }
            }
            if (-not $want) { Fail "checksums.txt has no entry for $name." }
            $got = (Get-FileHash -Algorithm SHA256 -Path (Join-Path $work $name)).Hash.ToLowerInvariant()
            if ($want -ne $got) { Fail "checksum mismatch for $name (expected $want, got $got); nothing was installed." }

            $unpacked = Join-Path $work 'unpacked'
            try {
                Expand-Archive -Path (Join-Path $work $name) -DestinationPath $unpacked
            } catch {
                Fail "could not unpack $name."
            }
            $exe = Join-Path $unpacked 'provenance.exe'
            if (-not (Test-Path -LiteralPath $exe -PathType Leaf)) { Fail "$name holds no provenance.exe." }

            New-Item -ItemType Directory -Force -Path $bindir | Out-Null
            $dest = Join-Path $bindir 'provenance.exe'
            $tmp = "$dest.new"
            Copy-Item -LiteralPath $exe -Destination $tmp -Force
            Move-Item -LiteralPath $tmp -Destination $dest -Force
            return $true
        } finally {
            Remove-Item -Recurse -Force -LiteralPath $work -ErrorAction SilentlyContinue
        }
    }

    function Install-FromSource([string]$ref) {
        if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
            Fail "Go is required to build provenance, and 'go' was not found on PATH.`nInstall Go from https://go.dev/doc/install and run this script again."
        }
        Write-Host "Building provenance ($ref) with $(go version)"
        & go install "$Module@$ref"
        if ($LASTEXITCODE -ne 0) {
            Fail "'go install $Module@$ref' failed. Check the ref and your network; the Go module proxy can lag a few minutes behind a fresh push."
        }
        $dir = (& go env GOBIN).Trim()
        if (-not $dir) { $dir = Join-Path ((& go env GOPATH).Trim()) 'bin' }
        if (-not (Test-Path -LiteralPath (Join-Path $dir 'provenance.exe'))) {
            Fail "expected $dir\provenance.exe after go install, but it is not there."
        }
        return $dir
    }

    $bindir = if ($env:PROVENANCE_BIN_DIR) { $env:PROVENANCE_BIN_DIR } else { Join-Path $env:LOCALAPPDATA 'Programs\provenance\bin' }

    if ($env:PROVENANCE_REF) {
        $bindir = Install-FromSource $env:PROVENANCE_REF
    } elseif (Install-Release $env:PROVENANCE_VERSION $bindir) {
        # installed
    } elseif ($env:PROVENANCE_VERSION) {
        Fail "provenance $env:PROVENANCE_VERSION is not available."
    } else {
        [Console]::Error.WriteLine('Falling back to building the pinned commit from source.')
        $bindir = Install-FromSource $DefaultRef
    }

    Write-Host "Installed $(Join-Path $bindir 'provenance.exe')"
    $onPath = $false
    foreach ($p in ($env:PATH -split ';')) {
        if ($p -and ($p.TrimEnd('\') -ieq $bindir.TrimEnd('\'))) { $onPath = $true }
    }
    if (-not $onPath) {
        Write-Host ''
        Write-Host "$bindir is not on your PATH. Add it for your account, for example:"
        Write-Host "    [Environment]::SetEnvironmentVariable('Path', `"$bindir;`" + [Environment]::GetEnvironmentVariable('Path', 'User'), 'User')"
    }
    if (-not (Get-Command sh -ErrorAction SilentlyContinue) -and -not (Get-Command git -ErrorAction SilentlyContinue)) {
        Write-Host ''
        Write-Host 'provenance runs spec commands with the sh of Git for Windows; install it from https://git-scm.com/download/win.'
    }
    Write-Host @'
Nothing else was changed. Next steps, when you want them:
  New repository:
    provenance init                  scaffold .provenance.yml and the records directory
  Repository with v1 (linespec) records:
    provenance migrate --plan        show what migrate would do; writes nothing
    provenance migrate               convert the records to v2
  Either way:
    provenance hooks install         install the git hooks (existing ones are kept as .bak)
'@
}
