; ============================================================================
;  Compass - Instalador generico para proyectos (Inno Setup 7 / Unicode)
;
;  Lo genera Compass en tiempo de release: el binario embebe esta plantilla y
;  sustituye los marcadores @...@ por los valores del proyecto antes de invocar
;  ISCC.exe. NO se ejecuta a mano.
;
;  Sirve tanto para un unico exe como para una carpeta de release completa;
;  los bloques [Files] y [UninstallDelete] se generan en Go segun el caso.
; ============================================================================

[Setup]
AppName=@APPNAME@
AppVersion=@APPVER@
AppPublisher=@APPNAME@
AppId=Compass-@REGKEY@
DefaultDirName={localappdata}\Programs\@APPNAME@
DefaultGroupName=@APPNAME@
DirExistsWarning=no
AppendDefaultDirName=no
DisableDirPage=no
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
OutputBaseFilename=@OUTFILEBASE@
OutputDir=@OUTFILEDIR@
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
ShowLanguageDialog=no
LanguageDetectionMethod=locale
CloseApplications=no
RestartApplications=no
Uninstallable=yes
CreateUninstallRegKey=yes
UpdateUninstallLogAppName=yes
VersionInfoVersion=@APPVERNUM@
VersionInfoCompany=@APPNAME@
VersionInfoDescription=Instalador de @APPNAME@
VersionInfoProductName=@APPNAME@
VersionInfoProductVersion=@APPVERNUM@
; Las tres tareas vienen marcadas siempre: Inno 7 recuerda la seleccion previa
; si UsePreviousTasks=no no se especifica, y no existe el flag "checked".
UsePreviousTasks=no
@SETUPICON@
@UNINSTICON@
@WIZARDIMAGES@

[Languages]
Name: "spanish"; MessagesFile: "compiler:Languages\Spanish.isl"

[Files]
@PAYLOAD_FILES@

[Icons]
@STARTMENU_ICON@
@DESKTOP_ICON@

[Tasks]
Name: "desktopicon"; Description: "Crear un acceso directo en el escritorio"; GroupDescription: "Accesos directos:"
Name: "startmenuicon"; Description: "Crear un acceso directo en el menú Inicio"; GroupDescription: "Accesos directos:"
Name: "taskbarpin"; Description: "Anclar a la barra de tareas (según versión de Windows)"; GroupDescription: "Accesos directos:"

[Registry]
Root: HKCU; Subkey: "Software\@REGKEY@"; ValueType: string; ValueName: "InstallDir"; ValueData: "{app}"; Flags: uninsdeletekey

[Run]
Filename: "{app}\@APPEXE@"; Description: "Ejecutar @APPNAME@ ahora"; Flags: nowait postinstall skipifsilent

[InstallDelete]
; Resto del desinstalador NSIS de versiones anteriores.
Type: files; Name: "{app}\Uninstall.exe"

[UninstallDelete]
Type: files; Name: "{app}\Uninstall.exe"
@PAYLOAD_UNINSTALL@

[Code]
// Anclar a la barra de tareas: best-effort, sin abrir la app si Windows no
// expone el verbo. Usar {group} (Inicio del usuario), nunca {commonprograms}.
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
    FolderPath := ExpandConstant('{group}');
    Folder := Shell.NameSpace(FolderPath);
    if VarIsNull(Folder) or VarIsEmpty(Folder) then exit;
    Item := Folder.ParseName('@APPNAME@.lnk');
    if VarIsNull(Item) or VarIsEmpty(Item) then exit;
    Item.InvokeVerb('taskbarpin');
  except
    // Windows puede no exponer el verbo: nunca abortar la instalacion.
  end;
end;

// El sidecar del motor de WhatsApp puede seguir en uso al actualizar.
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
