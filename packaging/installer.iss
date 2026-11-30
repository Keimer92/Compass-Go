; ============================================================================
;  Compass Go - Instalador autónomo (Inno Setup 7 / Unicode)
;
;  Plantilla versionada en packaging\installer.iss. dist.bat la copia a
;  dist\installer.iss y la compila con ISCC.exe. No editar la copia de dist\:
;  se sobrescribe en cada build.
;
;  Directivas que pasa dist.bat:
;    /DAppIcon=...    icono del asistente y del desinstalador
;    /DOutFile=...    nombre del .exe de salida
;    /DAppVer=...     versión del producto
;    /DCompression=...  zlib (rápido, --fast) o lzma2/solid (distribución)
; ============================================================================

#define AppName "Compass Go"
#define AppExe  "compass-go.exe"
#ifndef AppVer
  #define AppVer "1.0.0"
#endif
#define RegKey  "CompassGo"
#define UninstKey "Software\Microsoft\Windows\CurrentVersion\Uninstall\" + RegKey

[Setup]
AppName={#AppName}
AppVersion={#AppVer}
AppPublisher={#AppName}
AppPublisherURL=https://github.com/Keimer92
AppSupportURL=https://github.com/Keimer92
DefaultDirName={localappdata}\Programs\Keimer
DefaultGroupName={#AppName}
DirExistsWarning=no
AppendDefaultDirName=no
DisableDirPage=no
PrivilegesRequired=lowest
OutputBaseFilename=CompassGo-Setup
OutputDir={#IfDef OutFile}{#OutFile}{#Else}.{#EndIf}
Compression={#IfDef Compression}{#Compression}{#Else}lzma2{#EndIf}
; zlib no existe en Inno Setup 7: el modo rápido usa zip (sin solid compression).
#ifdef FAST
  SolidCompression=no
#else
  SolidCompression=yes
#endif
; El.icono del propio Setup.exe y del desinstalador es siempre el de Compass.
; dist.bat pasa /DAppIcon=payload\CompassGo.ico (ruta relativa a dist\).
#ifdef AppIcon
  SetupIconFile={#AppIcon}
  UninstallDisplayIcon={app}\CompassGo.ico
#endif
; Imagenes del asistente generadas desde el mismo icono. Sin estas directivas
; Inno 7 pinta su propia marca generica en la ventana de instalacion.
#ifdef WizardImage
  WizardImageFile={#WizardImage}
#endif
#ifdef WizardSmallImage
  WizardSmallImageFile={#WizardSmallImage}
#endif
WizardStyle=modern
LicenseFile=
ShowLanguageDialog=no
LanguageDetectionMethod=locale
InfoBeforeFile=
DisableProgramGroupPage=yes
CloseApplications=no
RestartApplications=no
VersionInfoVersion={#AppVer}.0
VersionInfoCompany={#AppName}
VersionInfoDescription=Instalador de {#AppName}
VersionInfoProductName={#AppName}
VersionInfoProductVersion={#AppVer}.0
Uninstallable=yes
CreateUninstallRegKey=yes
UpdateUninstallLogAppName=yes
UninstallLogMode=append
; Inno recuerda que tareas se marcaron la vez anterior: con eso, una
; actualizacion puede mostrar "Crear acceso directo" desmarcado. Siempre se
; parte de las tres marcadas.
UsePreviousTasks=no

[Languages]
Name: "spanish"; MessagesFile: "compiler:Languages\Spanish.isl"

[Files]
; El payload lo genera dist.bat en dist\payload. Recursivo, con reemplazo.
; BeforeInstall cierra los sidecars en uso para que DeleteFile no falle con 5.
Source: "payload\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs; BeforeInstall: CloseWhatsappHosts

[Icons]
; El icono del acceso es el .ico de la marca, no el del exe: el binario puede
; compilarse sin go-winres y entonces no tendria recursos embebidos.
Name: "{group}\{#AppName}"; Filename: "{app}\{#AppExe}"; IconFilename: "{app}\CompassGo.ico"; Comment: "Abrir {#AppName}"; Tasks: startmenuicon
Name: "{autodesktop}\{#AppName}"; Filename: "{app}\{#AppExe}"; IconFilename: "{app}\CompassGo.ico"; Tasks: desktopicon

[Tasks]
; Inno 7 no tiene un flag "checked": las tareas vienen marcadas por defecto.
; UsePreviousTasks=no (en [Setup]) evita que recupere desmarcadas de una
; instalacion anterior, y checkedonce se quitó porque desmarca al actualizar.
; startmenuicon controla el acceso de [Icons]; taskbarpin corre en ssPostInstall.
Name: "desktopicon"; Description: "Crear un acceso directo en el escritorio"; GroupDescription: "Accesos directos:"
Name: "startmenuicon"; Description: "Crear un acceso directo en el menú Inicio"; GroupDescription: "Accesos directos:"
Name: "taskbarpin"; Description: "Anclar a la barra de tareas (según versión de Windows)"; GroupDescription: "Accesos directos:"

[Registry]
; PATH del usuario. Inno Setup preserva entradas existentes; {olddata} es el valor previo.
Root: HKCU; Subkey: "Environment"; ValueType: expandsz; ValueName: "Path"; ValueData: "{olddata};{app}"; Check: NeedsAddPath('{app}')
Root: HKCU; Subkey: "Software\{#RegKey}"; ValueType: string; ValueName: "InstallDir"; ValueData: "{app}"; Flags: uninsdeletekey
Root: HKCU; Subkey: "{#UninstKey}"; ValueType: string; ValueName: "DisplayName"; ValueData: "{#AppName}"; Flags: uninsdeletekey
Root: HKCU; Subkey: "{#UninstKey}"; ValueType: string; ValueName: "UninstallString"; ValueData: "{app}\unins000.exe"; Flags: uninsdeletekey
Root: HKCU; Subkey: "{#UninstKey}"; ValueType: string; ValueName: "DisplayIcon"; ValueData: "{app}\{#AppExe},0"; Flags: uninsdeletekey
Root: HKCU; Subkey: "{#UninstKey}"; ValueType: string; ValueName: "DisplayVersion"; ValueData: "{#AppVer}"; Flags: uninsdeletekey

[Run]
; Registrar el menú contextual tras instalar (silencioso desde el instalador).
Filename: "{app}\{#AppExe}"; Parameters: "--task context-menu-install"; Flags: runhidden; StatusMsg: "Registrando menú contextual..."
Filename: "{app}\{#AppExe}"; Description: "Ejecutar {#AppName} ahora"; Flags: nowait postinstall skipifsilent

[UninstallRun]
Filename: "{app}\{#AppExe}"; Parameters: "--task context-menu-uninstall"; Flags: runhidden; RunOnceId: "CompassGoContextMenuUninstall"

[InstallDelete]
; Restos de versiones anteriores (backup del exe y desinstalador NSIS). Inno
; solo borra lo que el instalo, asi que hay que quitarlos explicitamente.
Type: files; Name: "{app}\compass-go.exe.bak"
Type: files; Name: "{app}\Uninstall.exe"

[UninstallDelete]
; Kits completos: Inno borra lo que instalo, pero los archivos generados por el
; motor (host\, bundle, .key) pueden quedar. Se limpia explicitamente.
Type: filesandordirs; Name: "{app}\Kit-Whatsapp"
Type: filesandordirs; Name: "{app}\Kit-D1"
; Restos de la epoca de NSIS / backups del binario.
Type: files; Name: "{app}\compass-go.exe.bak"
Type: files; Name: "{app}\Uninstall.exe"

[Code]
function NeedsAddPath(Param: String): Boolean;
var
  OrigPath: String;
begin
  if not RegQueryStringValue(HKEY_CURRENT_USER, 'Environment', 'Path', OrigPath) then
  begin
    Result := True;
    exit;
  end;
  Result := Pos(';' + Param + ';', ';' + OrigPath + ';') = 0;
end;

// Anclar a la barra de tareas: best-effort, sin abrir la app si Windows no
// expone el verbo (InvokeVerb de Shell.Application,no ExecShell).
procedure TryPinTaskbar();
var
  Shell: Variant;
  Folder: Variant;
  Item: Variant;
  FolderPath: String;
begin
  if WizardSilent then exit;
  try
    Shell := CreateOleObject('Shell.Application');
    // {group} es la carpeta real del menu Inicio de este usuario. {commonprograms}
    // puede ser nulo en instalaciones sin carpeta comun, de ahi el Runtime error.
    FolderPath := ExpandConstant('{group}');
    Folder := Shell.NameSpace(FolderPath);
    if VarIsNull(Folder) or VarIsEmpty(Folder) then exit;
    Item := Folder.ParseName('{#AppName}.lnk');
    if VarIsNull(Item) or VarIsEmpty(Item) then exit;
    Item.InvokeVerb('taskbarpin');
  except
    // Best-effort: Windows puede no exponer el verbo. Nunca abortar la instalacion.
  end;
end;

// Cierra procesos del sidecar del motor de WhatsApp que puedan estar en uso
// (GymPro, School Tracker...). Si no, Inno Setup no puede reemplazar
// whatsapp-host.exe y muestra "DeleteFile falló; código 5".
procedure CloseWhatsappHosts();
var
  ExitCode: Integer;
begin
  Exec('cmd.exe', '/c taskkill /f /im whatsapp-host.exe /t >nul 2>&1',
       ExpandConstant('{tmp}'), 0, ewWaitUntilTerminated, ExitCode);
end;

procedure CurStepChanged(CurStep: TSetupStep);
begin
  if (CurStep = ssPostInstall) and WizardIsTaskSelected('taskbarpin') then
    TryPinTaskbar();
end;
