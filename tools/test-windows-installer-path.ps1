# This test temporarily replaces the runner account's registered PATH.
param([switch]$AllowUserPathWrites)

$ErrorActionPreference = 'Stop'
if (-not $AllowUserPathWrites -or $env:GITHUB_ACTIONS -cne 'true' -or
    $env:RUNNER_ENVIRONMENT -cne 'github-hosted' -or [Environment]::OSVersion.Platform -ne [PlatformID]::Win32NT) {
    throw 'This test requires explicit opt-in on a GitHub-hosted Windows runner.'
}

$installer = Join-Path $PSScriptRoot '..\install.ps1'
$tokens = $null
$parseErrors = $null
$ast = [Management.Automation.Language.Parser]::ParseFile($installer, [ref]$tokens, [ref]$parseErrors)
if ($parseErrors.Count) { throw ($parseErrors | Out-String) }
# Load the real functions without downloading or installing Jutsu.
foreach ($definition in $ast.EndBlock.Statements | Where-Object { $_ -is [Management.Automation.Language.FunctionDefinitionAst] }) {
    . ([scriptblock]::Create($definition.Extent.Text))
}

function Assert-UserPath([string]$Value, [Microsoft.Win32.RegistryValueKind]$Kind) {
    if ($key.GetValue('Path', $null, $raw) -cne $Value -or $key.GetValueKind('Path') -ne $Kind) {
        throw "Expected user PATH '$Value' with type $Kind."
    }
    if ($key.GetValueNames() -like 'JUTSU_INSTALLER_REFRESH_*') {
        throw 'The environment change notification left a registry value behind.'
    }
}

$key = [Microsoft.Win32.Registry]::CurrentUser.CreateSubKey('Environment')
$raw = [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames
try {
    $hadPath = $key.GetValueNames() -contains 'Path'
    if ($hadPath) {
        $savedPath = $key.GetValue('Path', $null, $raw)
        $savedKind = $key.GetValueKind('Path')
    }
    try {
        $destination = Join-Path $env:RUNNER_TEMP ('jutsu-path-test-' + [Guid]::NewGuid())
        $expandable = '%USERPROFILE%\bin'
        $key.SetValue('Path', $expandable, [Microsoft.Win32.RegistryValueKind]::ExpandString)
        if ((Get-JutsuUserPath) -cne $expandable) { throw 'Read expanded the user PATH.' }
        Update-JutsuUserPath (Join-Path $env:USERPROFILE 'bin')
        Assert-UserPath $expandable ExpandString
        Update-JutsuUserPath $destination
        Assert-UserPath "$expandable;$destination" ExpandString
        Update-JutsuUserPath $destination
        Assert-UserPath "$expandable;$destination" ExpandString

        $key.SetValue('Path', 'C:\Existing', [Microsoft.Win32.RegistryValueKind]::String)
        Update-JutsuUserPath $destination
        Assert-UserPath "C:\Existing;$destination" String

        $key.DeleteValue('Path')
        Update-JutsuUserPath $destination
        Assert-UserPath $destination ExpandString
    } finally {
        if ($hadPath) {
            $key.SetValue('Path', $savedPath, $savedKind)
        } else {
            $key.DeleteValue('Path', $false)
        }
        if (Get-Command Send-JutsuEnvironmentChange -ErrorAction SilentlyContinue) { Send-JutsuEnvironmentChange }
    }
} finally {
    $key.Dispose()
}
Write-Host 'Windows user PATH checks passed.'
