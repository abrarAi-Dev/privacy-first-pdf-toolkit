# BentoPDF Local Host edition installer for Windows.
# Original project: BentoPDF by Alam, https://github.com/alam00000/bentopdf
# License: AGPL-3.0. Per-user install, no admin rights needed.
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing

$SourceDir = Split-Path -Parent $PSScriptRoot
$InstallDir = Join-Path $env:LOCALAPPDATA 'BentoPDFLocalHost'
$DataDir = Join-Path $env:USERPROFILE '.bentopdf-local-host'

# --- Permission tab -------------------------------------------------------
$form = New-Object System.Windows.Forms.Form
$form.Text = 'BentoPDF on this PC'
$form.Size = New-Object System.Drawing.Size(560, 430)
$form.StartPosition = 'CenterScreen'

$text = New-Object System.Windows.Forms.Label
$text.Location = New-Object System.Drawing.Point(20, 15)
$text.Size = New-Object System.Drawing.Size(500, 250)
$text.Text = @"
Use this PC as the local host?

Allow local host: BentoPDF runs from this PC at a private localhost address. It can keep its own cache and temporary working files here, and use available memory through parallel browser workers, so large PDFs work at their best speed without uploading your files.

Not now: BentoPDF stays in lighter browser mode. Some advanced tools may need internet the first time they load.

Folder access is separate. This tool only reads or saves in folders you pick. It never scans your whole drive.

You can change this decision later in Settings > Local host. No reinstall needed.
"@
$form.Controls.Add($text)

$startup = New-Object System.Windows.Forms.CheckBox
$startup.Text = 'Start local host when I sign in'
$startup.Location = New-Object System.Drawing.Point(20, 280)
$startup.Size = New-Object System.Drawing.Size(300, 25)
$form.Controls.Add($startup)

$allow = New-Object System.Windows.Forms.Button
$allow.Text = 'Allow local host'
$allow.Location = New-Object System.Drawing.Point(20, 330)
$allow.Size = New-Object System.Drawing.Size(160, 40)
$allow.Add_Click({ $form.Tag = $true; $form.Close() })
$form.Controls.Add($allow)

$deny = New-Object System.Windows.Forms.Button
$deny.Text = 'Not now'
$deny.Location = New-Object System.Drawing.Point(200, 330)
$deny.Size = New-Object System.Drawing.Size(120, 40)
$deny.Add_Click({ $form.Tag = $false; $form.Close() })
$form.Controls.Add($deny)

[void]$form.ShowDialog()
$allowed = [bool]$form.Tag
$startAtSignIn = $allowed -and $startup.Checked

# --- Install files --------------------------------------------------------
New-Item -ItemType Directory -Force -Path $InstallDir, $DataDir | Out-Null
Copy-Item -Recurse -Force (Join-Path $PSScriptRoot '*') (Join-Path $InstallDir 'local-host') -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force -Path (Join-Path $InstallDir 'local-host') | Out-Null
Copy-Item -Recurse -Force (Join-Path $PSScriptRoot '*') (Join-Path $InstallDir 'local-host')
if (Test-Path (Join-Path $SourceDir 'dist')) {
  Copy-Item -Recurse -Force (Join-Path $SourceDir 'dist') (Join-Path $InstallDir 'dist')
}

$settings = @{
  localHost = $allowed
  performance = if ($allowed) { 'best' } else { 'light' }
  startAtSignIn = $startAtSignIn
  port = 8080
} | ConvertTo-Json
Set-Content -Path (Join-Path $DataDir 'settings.json') -Value $settings -Encoding UTF8

# --- Shortcuts ------------------------------------------------------------
$shell = New-Object -ComObject WScript.Shell
function New-Shortcut($Path, $Target, $Arguments) {
  $link = $shell.CreateShortcut($Path)
  $link.TargetPath = $Target
  $link.Arguments = $Arguments
  $link.WorkingDirectory = $InstallDir
  $link.Save()
}
$node = (Get-Command node -ErrorAction SilentlyContinue).Source
$serverJs = Join-Path $InstallDir 'local-host\server.js'
$desktop = [Environment]::GetFolderPath('Desktop')
$startMenu = Join-Path ([Environment]::GetFolderPath('StartMenu')) 'Programs'

if ($node) {
  New-Shortcut (Join-Path $desktop 'BentoPDF Local Host.lnk') $node "`"$serverJs`""
  New-Shortcut (Join-Path $startMenu 'BentoPDF Local Host.lnk') $node "`"$serverJs`""
  # Settings shortcut always exists, even after a denial, so the choice can change later.
  New-Shortcut (Join-Path $desktop 'BentoPDF Local Host Settings.lnk') $node "`"$serverJs`""
  if ($startAtSignIn) {
    $startupDir = [Environment]::GetFolderPath('Startup')
    New-Shortcut (Join-Path $startupDir 'BentoPDF Local Host.lnk') $node "`"$serverJs`""
  }
} else {
  [System.Windows.Forms.MessageBox]::Show(
    'Node.js was not found. Files and settings were installed. Install the free Node.js LTS, then run local-host\server.js. Settings > Local host will open at http://127.0.0.1:8080/local-host',
    'BentoPDF Local Host') | Out-Null
}

$message = if ($allowed) {
  'Local host allowed. Start BentoPDF Local Host from your desktop, then open http://127.0.0.1:8080'
} else {
  'Okay, not now. You can allow it later from BentoPDF Local Host Settings on your desktop.'
}
[System.Windows.Forms.MessageBox]::Show($message, 'BentoPDF Local Host') | Out-Null
