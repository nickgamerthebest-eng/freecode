# Instalador do FreeCode (Windows) — instala pro usuário atual, sem admin.
# Copia o FreeCode.exe pra %LOCALAPPDATA%\FreeCode, cria atalhos no
# Desktop e no Menu Iniciar, deixa o comando `freecode` no PATH do
# usuário (sem admin, sem duplicar) e registra desinstalador.
$ErrorActionPreference = "Stop"
$src = Join-Path $PSScriptRoot "FreeCode.exe"
if (-not (Test-Path $src)) { $src = Join-Path (Get-Location) "FreeCode.exe" }
if (-not (Test-Path $src)) { Write-Host "FreeCode.exe nao encontrado ao lado do instalador."; exit 1 }
$dest = Join-Path $env:LOCALAPPDATA "FreeCode"
New-Item -ItemType Directory -Force -Path $dest | Out-Null
Copy-Item $src (Join-Path $dest "FreeCode.exe") -Force
$exe = Join-Path $dest "FreeCode.exe"
$shell = New-Object -ComObject WScript.Shell
foreach ($linkPath in @(
  (Join-Path ([Environment]::GetFolderPath("Desktop")) "FreeCode.lnk"),
  (Join-Path ([Environment]::GetFolderPath("Programs")) "FreeCode.lnk"))) {
  $link = $shell.CreateShortcut($linkPath)
  $link.TargetPath = $exe
  $link.WorkingDirectory = $dest
  $link.IconLocation = $exe
  $link.Description = "FreeCode - agente de codigo gratuito"
  $link.Save()
}
# Shim pro terminal: `freecode`, `freecode cli`, `freecode version`...
# (o FreeCode.exe na mesma pasta ja resolveria pelo PATH; o .cmd garante
# o comando mesmo se o exe for renomeado/movido dentro da pasta)
$shim = Join-Path $dest "freecode.cmd"
@"
@echo off
rem FreeCode no terminal: repassa os argumentos pro FreeCode.exe
"%~dp0FreeCode.exe" %*
"@ | Set-Content -Encoding ASCII $shim
# PATH do usuario (sem admin): adiciona %LOCALAPPDATA%\FreeCode sem duplicar
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ([string]::IsNullOrEmpty($userPath)) { $userPath = "" }
$entries = @($userPath -split ";" | Where-Object { $_ -ne "" })
$already = $entries | Where-Object { $_.TrimEnd("\") -ieq $dest.TrimEnd("\") }
if (-not $already) {
  $newPath = (@($entries) + $dest) -join ";"
  [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
  Write-Host "Pasta adicionada ao PATH do usuario: $dest"
} else {
  Write-Host "O PATH do usuario ja tinha $dest (nada duplicado)."
}
if (($env:Path -split ";") -notcontains $dest) { $env:Path = "$env:Path;$dest" }
# Desinstalador simples (remove atalhos, a pasta, o PATH e o registro)
$uninst = Join-Path $dest "Desinstalar-FreeCode.ps1"
$uninstBody = @'
$dest = '__DEST__'
Remove-Item (Join-Path ([Environment]::GetFolderPath('Desktop')) 'FreeCode.lnk') -ErrorAction SilentlyContinue
Remove-Item (Join-Path ([Environment]::GetFolderPath('Programs')) 'FreeCode.lnk') -ErrorAction SilentlyContinue
$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
if ($userPath) {
  $entries = @($userPath -split ';' | Where-Object { $_ -ne '' -and $_.TrimEnd('\') -ine $dest.TrimEnd('\') })
  [Environment]::SetEnvironmentVariable('Path', ($entries -join ';'), 'User')
}
Remove-Item 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\FreeCode' -Recurse -Force -ErrorAction SilentlyContinue
Remove-Item -Recurse -Force $dest -ErrorAction SilentlyContinue
Write-Host 'FreeCode desinstalado (atalhos, pasta e PATH limpos). Suas configuracoes em ~/.freecode foram mantidas.'
'@
$uninstBody.Replace('__DEST__', $dest) | Set-Content -Encoding UTF8 $uninst
$reg = "HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\FreeCode"
New-Item -Path $reg -Force | Out-Null
Set-ItemProperty $reg DisplayName "FreeCode"
Set-ItemProperty $reg DisplayVersion "v1.2.1-beta"
Set-ItemProperty $reg Publisher "Instala Ai"
Set-ItemProperty $reg InstallLocation $dest
Set-ItemProperty $reg UninstallString "powershell -ExecutionPolicy Bypass -File `"$uninst`""
Write-Host "FreeCode instalado em $dest"
Write-Host "Atalhos criados no Desktop e no Menu Iniciar."
Write-Host "No terminal (abra um terminal NOVO pra valer o PATH): freecode | freecode cli | freecode version"
