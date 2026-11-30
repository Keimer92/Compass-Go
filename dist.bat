@echo off
setlocal
title Generando Compass Go en dist...
echo.
echo =============================================
echo   Compass Go - Generar instalador en dist\
echo =============================================
echo.

REM ---------------------------------------------------------------
REM  Flags:  dist.bat                 compila + genera el instalador
REM          dist.bat --no-installer  solo prepara dist\payload
REM          dist.bat --fast          compresion zlib (rapida, instalador mayor)
REM          dist.bat --with-node     incluye node.exe (sidecar) en el payload
REM
REM  Por defecto NO se empaqueta node.exe: los proyectos usan el Node 20+
REM  instalado en el sistema (PATH). Usa --with-node para volver al sidecar.
REM ---------------------------------------------------------------
set "MAKE_INSTALLER=1"
set "FAST=0"
set "NO_NODE=1"
:parse
if "%~1"=="" goto parsed
if /i "%~1"=="--no-installer" set "MAKE_INSTALLER=0"
if /i "%~1"=="--no-dist"      set "MAKE_INSTALLER=0"
if /i "%~1"=="--fast"         set "FAST=1"
if /i "%~1"=="--no-node"      set "NO_NODE=1"
if /i "%~1"=="--with-node"    set "NO_NODE=0"
shift
goto parse
:parsed

REM Inno Setup 7 (ISCC.exe). Se busca en Program Files y en Program Files (x86).
set "ISCC=%ProgramFiles%\Inno Setup 7\ISCC.exe"
if not exist "%ISCC%" set "ISCC=%ProgramFiles(x86)%\Inno Setup 7\ISCC.exe"

where go >nul 2>nul
if errorlevel 1 (
    echo [ERROR] Go no esta instalado o no esta en el PATH.
    echo.
    echo   1. Ve a https://go.dev/dl/
    echo   2. Instala Go y abre una consola nueva
    echo   3. Vuelve a ejecutar dist.bat
    echo.
    pause
    exit /b 1
)

if not exist "go.mod" (
    echo [ERROR] No se encuentra go.mod.
    echo         Ejecuta dist.bat desde la raiz del proyecto Compass Go.
    echo.
    pause
    exit /b 1
)
echo.

REM ---------------------------------------------------------------
REM  0. Iconos .ico desde los .png de assets\icon (si faltan)
REM ---------------------------------------------------------------
if not exist "assets\icon\CompassGo.ico" if exist "assets\icon\Compass Go.png" (
    powershell -NoLogo -NoProfile -ExecutionPolicy Bypass -File "packaging\make_icons.ps1" -Source "assets\icon\Compass Go.png" -Out "assets\icon\CompassGo.ico" >nul 2>nul
)
if not exist "assets\icon\VibeCoding.ico" if exist "assets\icon\Vibe Coding.png" (
    powershell -NoLogo -NoProfile -ExecutionPolicy Bypass -File "packaging\make_icons.ps1" -Source "assets\icon\Vibe Coding.png" -Out "assets\icon\VibeCoding.ico" >nul 2>nul
)
if not exist "assets\icon\Git.ico" if exist "assets\icon\Git.png" (
    powershell -NoLogo -NoProfile -ExecutionPolicy Bypass -File "packaging\make_icons.ps1" -Source "assets\icon\Git.png" -Out "assets\icon\Git.ico" >nul 2>nul
)

REM ---------------------------------------------------------------
REM  1. Compilar directo a dist\payload
REM ---------------------------------------------------------------
echo [INFO] Compilando en dist\payload...
if not exist "dist\payload" mkdir "dist\payload"
where go-winres >nul 2>nul
if not errorlevel 1 (
    echo [INFO] Generando recursos de Windows con go-winres...
    go-winres make --in go-winres.json --out cmd\compass-web\rsrc --arch amd64,386 >nul
    if errorlevel 1 echo [WARN] go-winres fallo; se compila sin recursos.
) else (
    echo [AVISO] go-winres no encontrado: se compila sin icono ni version.
)
REM App GUI de Windows: -H=windowsgui evita que se abra una consola al arrancar.
REM Las tareas --task enganchan la consola padre en main.go (AttachParentConsole)
REM para seguir escribiendo en la ConPTY del terminal embebido.
echo [INFO] Compilando frontend Svelte...
REM Vite ya no vacia el outDir (conserva el .gitkeep de //go:embed), asi que
REM aqui se borra el bundle anterior para no acumular assets con hash viejo.
if exist "cmd\compass-web\frontend\dist\assets" rmdir /s /q "cmd\compass-web\frontend\dist\assets" >nul 2>nul
if exist "cmd\compass-web\frontend\dist\index.html" del /f /q "cmd\compass-web\frontend\dist\index.html" >nul 2>nul
pushd frontend
call npm run build
if errorlevel 1 ( popd & echo [ERROR] Fallo el build de Svelte. & exit /b 1 )
popd
echo [OK] Frontend compilado.

REM -tags production: el binario distribuido ignora FRONTEND_DEVSERVER_URL, de
REM modo que siempre sirve el bundle embebido (dev.bat usa la otra rama).
go build -tags production -ldflags="-H=windowsgui" -o "dist\payload\compass-go.exe" ./cmd/compass-web
if errorlevel 1 (
    echo.
    echo =============================================
    echo   [ERROR] La compilacion fallo.
    echo =============================================
    echo.
    pause
    exit /b 1
)
echo [OK] dist\payload\compass-go.exe generado.

REM Iconos junto al ejecutable (el instalador los empaqueta tal cual).
for %%I in (CompassGo.ico VibeCoding.ico Git.ico) do (
    if exist "assets\icon\%%I" copy /Y "assets\icon\%%I" "dist\payload\%%I" >nul 2>nul
)
echo [OK] Iconos copiados.
echo.

REM El kit de WhatsApp (motor canonico) viaja dentro del payload;
REM el instalador ya empaqueta payload\* con File /r.
REM
REM Se excluyen los artefactos de BUILD del motor (node_modules, out, examples):
REM en tiempo de ejecucion solo hacen falta node.exe + whatsapp-engine-bundle,
REM que ya viene compilado y es autocontenido. Con --no-node se omite ademas
REM node.exe y el proyecto usa el Node 20+ del sistema. Esto reduce el payload
REM de ~2418 archivos a ~30 y la instalacion de ~15 s a unos pocos segundos.
REM El repo ya NO guarda node.exe: --with-node lo copia del Node del PATH.
REM Se borra la copia previa porque /MIR + /XD no purga las carpetas excluidas.
set "RC_ERR="
if exist "Kit-Whatsapp" (
    if "%NO_NODE%"=="1" (
        echo [INFO] Copiando el kit de WhatsApp sin node.exe ^(--no-node^)...
        if exist "dist\payload\Kit-Whatsapp" rmdir /s /q "dist\payload\Kit-Whatsapp"
        robocopy "Kit-Whatsapp" "dist\payload\Kit-Whatsapp" /E /XD node_modules out examples /XF node.exe /NFL /NDL /NJH /NJS /NP >nul
        if errorlevel 8 set "RC_ERR=1"
    ) else (
        echo [INFO] Copiando el kit de WhatsApp a dist\payload sin artefactos de build...
        if exist "dist\payload\Kit-Whatsapp" rmdir /s /q "dist\payload\Kit-Whatsapp"
        robocopy "Kit-Whatsapp" "dist\payload\Kit-Whatsapp" /E /XD node_modules out examples /NFL /NDL /NJH /NJS /NP >nul
        if errorlevel 8 set "RC_ERR=1"
        REM El repo ya no guarda un node.exe: para el sidecar se toma el Node
        REM 20+ del sistema (el primero del PATH). Si no hay Node, se avisa y el
        REM instalador queda sin sidecar (los proyectos usarian el del PATH).
        if not exist "dist\payload\Kit-Whatsapp\node.exe" (
            for /f "delims=" %%I in ('where node 2^>nul') do (
                if not exist "dist\payload\Kit-Whatsapp\node.exe" (
                    copy /y "%%I" "dist\payload\Kit-Whatsapp\node.exe" >nul 2>nul
                )
            )
        )
        if not exist "dist\payload\Kit-Whatsapp\node.exe" (
            echo [WARN] No se encontro Node en el PATH: el payload va sin node.exe.
            echo        Instala Node 20+ o compila sin --with-node.
        )
    )
    if defined RC_ERR (
        echo [WARN] robocopy devolvio un error al copiar el kit; revisa dist\payload\Kit-Whatsapp.
    ) else (
        if "%NO_NODE%"=="1" (
            echo [OK] Kit de WhatsApp copiado ^(sin node.exe: los proyectos usaran Node 20+ del sistema^).
        ) else (
            echo [OK] Kit de WhatsApp copiado.
        )
    )
) else (
    echo [SKIP] No se encontro la carpeta "Kit-Whatsapp"; se omite.
)

REM Sidecar del motor para Flutter: se compila AQUI (no al etajar) para que el
REM binario instalado no necesite Go. El host resuelve node y el bundle, y
REM reenvia stdio; las apps Flutter lo lanzan en vez de node.
if exist "dist\payload\Kit-Whatsapp\go\whatsapp\cmd\host\main.go" (
    echo [INFO] Compilando whatsapp-host.exe ^(sidecar del motor^)...
    if not exist "dist\payload\Kit-Whatsapp\host" mkdir "dist\payload\Kit-Whatsapp\host" >nul 2>nul
    pushd "dist\payload\Kit-Whatsapp\go\whatsapp"
    set "GOWORK=off"
    go build -trimpath -o "..\..\host\whatsapp-host.exe" ./cmd/host
    set "GOWORK="
    popd
    if exist "dist\payload\Kit-Whatsapp\host\whatsapp-host.exe" (
        echo [OK] whatsapp-host.exe generado.
    ) else (
        echo [WARN] No se pudo compilar whatsapp-host.exe: las apps Flutter usaran node directo.
    )
)

REM Kit D1: viaja dentro del repo (subtree) y se copia al payload sin los
REM artefactos que se generan con npm install. Las acciones del panel que
REM usan npm (bootstrap/typecheck/dev/deploy) necesitan el "Instalar
REM dependencias" previo en la maquina de destino.
set "RC_ERR="
REM Versiones anteriores del payload usaban "Kit D1"; se elimina para no
REM empaquetar dos copias del kit en el mismo instalador.
if exist "dist\payload\Kit D1" rmdir /s /q "dist\payload\Kit D1" >nul 2>nul
if exist "Kit-D1" (
    echo [INFO] Copiando Kit-D1 a dist\payload sin node_modules...
    if exist "dist\payload\Kit-D1" rmdir /s /q "dist\payload\Kit-D1"
    robocopy "Kit-D1" "dist\payload\Kit-D1" /E /XD node_modules .wrangler dist out .git /NFL /NDL /NJH /NJS /NP >nul
    if errorlevel 8 set "RC_ERR=1"
    if defined RC_ERR (
        echo [WARN] robocopy devolvio un error al copiar Kit-D1; revisa dist\payload\Kit-D1.
    ) else (
        echo [OK] Kit-D1 copiado ^(sin node_modules: usa "Instalar dependencias" en el panel^).
    )
) else (
    echo [SKIP] No se encontro la carpeta "Kit-D1"; se omite.
)
echo.

if "%MAKE_INSTALLER%"=="0" (
    echo [SKIP] Instalador omitido por --no-installer. dist\payload queda listo.
    goto done
)

REM ---------------------------------------------------------------
REM  2. Generar el instalador autonomo en dist\
REM ---------------------------------------------------------------
echo [INFO] Preparando recursos del instalador...

REM El icono de la marca es obligatorio: lo usan el Setup.exe, los accesos
REM directos y las imagenes del asistente. Sin el, el instalador saldria con
REM la marca generica de Inno Setup.
if not exist "dist\payload\CompassGo.ico" (
    echo [ERROR] Falta dist\payload\CompassGo.ico.
    echo         No se puede generar el instalador sin el icono de Compass.
    exit /b 1
)
set "ICON_FLAG=/DAppIcon=payload\CompassGo.ico"

REM Imagenes del asistente de Inno 7 (164x314 y 55x55) desde el mismo icono.
set "WIZARD_FLAG="
if exist "packaging\make_wizard_images.ps1" (
    powershell -NoLogo -NoProfile -ExecutionPolicy Bypass -File "packaging\make_wizard_images.ps1" -Icon "assets\icon\CompassGo.ico" -OutWizard "dist\installer_wizard.bmp" -OutSmall "dist\installer_small.bmp" >nul 2>nul
)
if exist "dist\installer_wizard.bmp" if exist "dist\installer_small.bmp" (
    set "WIZARD_FLAG=/DWizardImage=installer_wizard.bmp /DWizardSmallImage=installer_small.bmp"
    echo [OK] Imagenes del asistente generadas con el icono de Compass.
) else (
    echo [WARN] No se generaron las imagenes del asistente; Inno usara las suyas.
)

REM Versión del producto y modo rápido para el instalador.
set "VER_FLAG=/DAppVer=1.0.0"
set "FAST_DEF="
if "%FAST%"=="1" set "FAST_DEF=/DFAST"

if "%FAST%"=="1" (
    echo [INFO] Compresion rapida zlib: instalador mayor pero mucho mas rapido.
)

REM dist\installer.iss se copia de la plantilla versionada en cada ejecucion:
REM dist\ es desechable.
if not exist "packaging\installer.iss" (
    echo [ERROR] Falta packaging\installer.iss.
    goto done
)
copy /Y "packaging\installer.iss" "dist\installer.iss" >nul
if errorlevel 1 (
    echo [ERROR] No se pudo copiar packaging\installer.iss a dist\.
    goto done
)
echo [OK] dist\installer.iss listo.

if not exist "%ISCC%" (
    echo [WARN] Inno Setup 7 no esta instalado; se omite el instalador.
    echo        Instala Inno Setup 7 desde https://jrsoftware.org/isinfo.php
    echo        y vuelve a ejecutar dist.bat.
    call :clean_assets
    goto done
)

REM Compresion: lzma2 solida para distribuir, zip para el ciclo rapido.
set "COMP_FLAG=/DCompression=lzma2"
if "%FAST%"=="1" set "COMP_FLAG=/DCompression=zip"

echo [INFO] Generando dist\CompassGo-Setup.exe con Inno Setup 7...
pushd "dist"
"%ISCC%" %ICON_FLAG% %WIZARD_FLAG% %VER_FLAG% %FAST_DEF% %COMP_FLAG% installer.iss
set "ISCC_RC=%errorlevel%"
popd
if not "%ISCC_RC%"=="0" (
    echo [ERROR] No se pudo generar el instalador con Inno Setup 7.
    echo        dist\installer.iss se conserva para diagnosticar.
    echo.
    exit /b 1
)
REM El .iss solo hace falta mientras compila ISCC: se borra para no dejar
REM restos en dist\ (el instalador ya lo lleva todo embebido).
call :clean_assets
echo [OK] dist\CompassGo-Setup.exe generado.
echo.

REM El instalador es autocontenido: el payload (y el temporal del .iss)
REM ya no hacen falta en dist\.
if exist "dist\payload" rmdir /s /q "dist\payload" >nul 2>nul
echo [OK] dist\payload eliminado (todo va dentro del instalador).
echo.

:done
echo =============================================
echo   [OK] dist listo
echo =============================================
if exist "dist\payload\compass-go.exe" echo   Payload:    %CD%\dist\payload\compass-go.exe
if "%MAKE_INSTALLER%"=="1" if exist "dist\CompassGo-Setup.exe" echo   Instalador: %CD%\dist\CompassGo-Setup.exe
echo.
exit /b 0

:clean_assets
if exist "dist\installer.iss" del /f /q "dist\installer.iss" >nul 2>nul
if exist "dist\installer_wizard.bmp" del /f /q "dist\installer_wizard.bmp" >nul 2>nul
if exist "dist\installer_small.bmp" del /f /q "dist\installer_small.bmp" >nul 2>nul
exit /b 0
