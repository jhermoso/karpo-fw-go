# Lee la entrada estándar entera y sale con 1 si lleva un nombre vetado (los de
# .claude/hooks/banned-names.ps1), sin imprimir la palabra. Si no lleva ninguno, sale con 0.
# Uso: git log -p --all | pwsh -NoProfile -File scripts/comprobar-nombres.ps1

$ErrorActionPreference = 'Stop'
[Console]::InputEncoding = [Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
. (Join-Path $PSScriptRoot '../.claude/hooks/banned-names.ps1')

$text = [Console]::In.ReadToEnd()
if (Test-BannedName $text) {
    Write-Host 'comprobar-nombres: hay un nombre vetado en la entrada.'
    exit 1
}
Write-Host ('comprobar-nombres: ningún nombre vetado en {0} caracteres.' -f $text.Length)
exit 0
