# Refresca la cache de iconos de Windows tras instalar/desinstalar Compass Go.
#
# Windows guarda una copia del icono de cada .exe/.lnk en su cache. Al cambiar
# assets\icon\CompassGo.ico y reinstalar, el acceso directo del escritorio, del
# menu Inicio y sobre todo el anclado a la barra de tareas pueden seguir
# mostrando el icono viejo durante dias. Este script lo fuerza.
#
# NUNCA reinicia Explorer: SHChangeNotify + ie4uinit -show piden al shell que
# relea los iconos sin cerrar ventanas, sin perder la sesion del Explorador y
# sin borrar iconcache_*.db (esos .db estan abiertos y obligaban a matar el
# proceso). Si el icono anclado tarda en cambiar, cierra sesion y vuelve a
# entrar: no merece la pena tumbar Explorer en cada instalacion.
#
# Uso:
#   powershell -File packaging\refresh_icons.ps1
#   powershell -File packaging\refresh_icons.ps1 -IconPath "%BINDIR%\CompassGo.ico" -StampPath "%LOCALAPPDATA%\compass\icon-stamp.txt"

param(
    [string]$IconPath = "",
    [string]$StampPath = "",
    # Se acepta por compatibilidad con llamadas antiguas; ya no tiene efecto.
    [switch]$Force
)

$ErrorActionPreference = 'SilentlyContinue'

# SHChangeNotify(SHCNE_ASSOCCHANGED, SHCNF_IDLIST, 0, 0): pide al shell que
# relea iconos y asociaciones sin reiniciar Explorer. Si Add-Type esta
# bloqueado (modo restringido), se sigue con ie4uinit.
try {
    Add-Type -Namespace CompassShell -Name Native -MemberDefinition @'
[System.Runtime.InteropServices.DllImport("shell32.dll")]
public static extern void SHChangeNotify(int eventId, int flags, System.IntPtr item1, System.IntPtr item2);
'@
    [CompassShell.Native]::SHChangeNotify(0x08000000, 0x0000, [IntPtr]::Zero, [IntPtr]::Zero)
} catch {
    # Sin SHChangeNotify; ie4uinit suele bastar.
}
& "$env:SystemRoot\System32\ie4uinit.exe" -show 2>$null | Out-Null

# El stamp solo guarda el hash del ultimo icono instalado, para diagnostico.
# Antes se usaba para decidir si se reconstruia la cache matando Explorer;
# ahora no dispara ninguna accion destructiva.
if ($IconPath -and $StampPath -and (Test-Path -LiteralPath $IconPath)) {
    $hash = (Get-FileHash -LiteralPath $IconPath -Algorithm SHA256).Hash
    $dir = Split-Path -Parent $StampPath
    if ($dir -and -not (Test-Path -LiteralPath $dir)) {
        New-Item -ItemType Directory -Path $dir -Force | Out-Null
    }
    Set-Content -LiteralPath $StampPath -Value $hash -NoNewline
}

Write-Host '[OK] Cache de iconos refrescada (sin reiniciar Explorer).'
exit 0
