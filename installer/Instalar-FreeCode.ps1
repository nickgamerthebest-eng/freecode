# Instalador do FreeCode (Windows) — instala pro usuário atual, sem admin.
# Copia o FreeCode.exe pra %LOCALAPPDATA%\FreeCode, cria atalhos no
# Desktop e no Menu Iniciar e registra desinstalador.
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
# Desinstalador simples
$uninst = Join-Path $dest "Desinstalar-FreeCode.ps1"
@"
Remove-Item (Join-Path ([Environment]::GetFolderPath('Desktop')) 'FreeCode.lnk') -ErrorAction SilentlyContinue
Remove-Item (Join-Path ([Environment]::GetFolderPath('Programs')) 'FreeCode.lnk') -ErrorAction SilentlyContinue
Remove-Item -Recurse -Force '$dest' -ErrorAction SilentlyContinue
Write-Host 'FreeCode desinstalado. Suas configuracoes em ~/.freecode foram mantidas.'
"@ | Set-Content -Encoding UTF8 $uninst
$reg = "HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\FreeCode"
New-Item -Path $reg -Force | Out-Null
Set-ItemProperty $reg DisplayName "FreeCode"
Set-ItemProperty $reg DisplayVersion "v0.7.0-beta"
Set-ItemProperty $reg Publisher "Instala Ai"
Set-ItemProperty $reg InstallLocation $dest
Set-ItemProperty $reg UninstallString "powershell -ExecutionPolicy Bypass -File `"$uninst`""
Write-Host "FreeCode instalado em $dest"
Write-Host "Atalhos criados no Desktop e no Menu Iniciar."
