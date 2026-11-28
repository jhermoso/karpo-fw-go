# Nombres vetados, compartidos por guard.ps1 y scripts/comprobar-nombres.ps1, que los cargan con
# dot-sourcing («. ruta/banned-names.ps1»).

# Nombres que no se escriben en este repositorio público (CLAUDE.md, «Nombres»). Se guardan como
# SHA-256 de la palabra en minúsculas para no escribirlos aquí tampoco.
$bannedHashes = @(
    '64622964bfa12a04e4bac3ba500416683abd55d61fccb3041cff26fe5bd0e062'
    'a00f708b02a29dc0ab88da2c290864949fc92f7eb357e8cec9ca5cf5caaa50ad'
) + @(([string]$env:KARPO_GUARD_EXTRA_HASHES) -split '[,\s]+' | Where-Object { $_ })  # para las pruebas
function Test-BannedName([string]$text) {
    if (-not $text) { return $false }
    $words = [System.Collections.Generic.HashSet[string]]::new()
    foreach ($m in [regex]::Matches($text, '\p{L}+')) {
        [void]$words.Add($m.Value.ToLowerInvariant())
        # También cada trozo de una palabra en camelCase o PascalCase.
        foreach ($p in [regex]::Matches($m.Value, '\p{Lu}+(?!\p{Ll})|\p{Lu}?\p{Ll}+')) { [void]$words.Add($p.Value.ToLowerInvariant()) }
    }
    $sha = [System.Security.Cryptography.SHA256]::Create()
    foreach ($w in $words) {
        $h = -join ($sha.ComputeHash([System.Text.Encoding]::UTF8.GetBytes($w)) | ForEach-Object { $_.ToString('x2') })
        if ($bannedHashes -contains $h) { return $true }
    }
    return $false
}
