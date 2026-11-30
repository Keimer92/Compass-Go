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
SolidCompression=yes
#ifndef NOHEADER
  #ifdef AppIcon
    SetupIconFile={#AppIcon}
    UninstallDisplayIcon={app}\{#AppExe}
  #endif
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

[Languages]
Name: "spanish"; MessagesFile: "compiler:Languages\Spanish.isl"

[Files]
; El payload lo genera dist.bat en dist\payload. Recursivo, con reemplazo.
Source: "payload\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs replaceexisting

[Icons]
Name: "{group}\{#AppName}"; Filename: "{app}\{#AppExe}"; IconFilename: "{app}\{#AppExe}"; Comment: "Abrir {#AppName}"
Name: "{autodesktop}\{#AppName}"; Filename: "{app}\{#AppExe}"; IconFilename: "{app}\{#AppExe}"; Tasks: desktopicon

[Tasks]
Name: "desktopicon"; Description: "Crear un acceso directo en el escritorio"; GroupDescription: "Accesos directos:"
Name: "startmenuicon"; Description: "Crear un acceso directo en el menú Inicio"; GroupDescription: "Accesos directos:"; Flags: checkedonce
Name: "taskbarpin"; Description: "Anclar a la barra de tareas (según versión de Windows)"; GroupDescription: "Accesos directos:"

[Registry]
; PATH del usuario. Inno Setup preserva entradas existentes; {olddata} es el valor previo.
Root: HKCU; Subkey: "Environment"; ValueType: expandsz; ValueName: "Path"; ValueData: "{olddata};{app}"; Check: NeedsAddPath('{app}'); Flags: uninsdeletevalueifempty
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
Filename: "{app}\{#AppExe}"; Parameters: "--task context-menu-uninstall"; Flags: runhidden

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
begin
  if not WizardSilent then
  begin
    Shell := CreateOleObject('Shell.Application');
    Folder := Shell.NameSpace(ExpandConstant('{commonprograms}'));
    if not VarIsNull(Folder) then
    begin
      Item := Folder.ParseName('{#AppName}.lnk');
      if not VarIsNull(Item) then
        Item.InvokeVerb('taskbarpin');
    end;
  end;
end;

procedure CurStepChanged(CurStep: TSetupStep);
begin
  if (CurStep = ssPostInstall) and WizardIsTaskSelected('taskbarpin') then
    TryPinTaskbar();
end;
