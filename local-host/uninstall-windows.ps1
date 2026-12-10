# Remove BentoPDF Local Host edition from this user account.
# Original project: BentoPDF by Alam, AGPL-3.0.
$InstallDir = Join-Path $env:LOCALAPPDATA 'BentoPDFLocalHost'
$desktop = [Environment]::GetFolderPath('Desktop')
$startMenu = Join-Path ([Environment]::GetFolderPath('StartMenu')) 'Programs'
$startupDir = [Environment]::GetFolderPath('Startup')

foreach ($path in @(
  (Join-Path $desktop 'BentoPDF Local Host.lnk'),
  (Join-Path $desktop 'BentoPDF Local Host Settings.lnk'),
  (Join-Path $startMenu 'BentoPDF Local Host.lnk'),
  (Join-Path $startMenu 'Uninstall BentoPDF Local Host.lnk'),
  (Join-Path $startupDir 'BentoPDF Local Host.lnk')
)) {
  Remove-Item -Force -ErrorAction SilentlyContinue $path
}
Remove-Item -Recurse -Force -ErrorAction SilentlyContinue $InstallDir
Write-Host 'BentoPDF Local Host removed. Your settings and cache in .bentopdf-local-host were kept.'
Write-Host 'Delete that folder too if you want a full clean removal.'
