# Genera las imagenes del asistente de Inno Setup 7 a partir del icono de
# Compass. Inno pinta sus propias imagenes genericas si no se las pasa, asi que
# sin este script el instalador no lleva la marca de Compass.
#
# Uso:
#   powershell -File packaging\make_wizard_images.ps1 `
#       -Icon assets\icon\CompassGo.ico `
#       -OutWizard dist\installer_wizard.bmp `
#       -OutSmall dist\installer_small.bmp
param(
    [string]$Icon = "assets\icon\CompassGo.ico",
    [string]$OutWizard = "dist\installer_wizard.bmp",
    [string]$OutSmall = "dist\installer_small.bmp"
)

$ErrorActionPreference = "Stop"
Add-Type -AssemblyName System.Drawing
# WPF decodifica los frames PNG del .ico con el alfa intacto; GDI+ directo
# (Icon.ToBitmap) los pinta como ruido en los iconos multi-tamano.
[void][System.Reflection.Assembly]::LoadWithPartialName("PresentationCore")
[void][System.Reflection.Assembly]::LoadWithPartialName("WindowsBase")

function Get-IconBitmap([string]$path, [int]$size) {
    $dec = New-Object System.Windows.Media.Imaging.IconBitmapDecoder(
        (New-Object System.Uri($path)),
        [System.Windows.Media.Imaging.BitmapCreateOptions]::PreservePixelFormat,
        [System.Windows.Media.Imaging.BitmapCacheOption]::OnLoad)
    $frame = @($dec.Frames) |
        Sort-Object -Property @{ Expression = { [math]::Abs($_.PixelWidth - $size) } } |
        Select-Object -First 1
    $enc = New-Object System.Windows.Media.Imaging.PngBitmapEncoder
    $enc.Frames.Add([System.Windows.Media.Imaging.BitmapFrame]::Create($frame))
    $ms = New-Object System.IO.MemoryStream
    $enc.Save($ms)
    $ms.Position = 0
    $tmp = New-Object System.Drawing.Bitmap($ms)
    $bmp = New-Object System.Drawing.Bitmap($tmp)  # copia independiente del stream
    $tmp.Dispose()
    $ms.Dispose()
    return $bmp
}

function New-Canvas([int]$width, [int]$height) {
    $bmp = New-Object System.Drawing.Bitmap($width, $height, [System.Drawing.Imaging.PixelFormat]::Format24bppRgb)
    $g = [System.Drawing.Graphics]::FromImage($bmp)
    $g.SmoothingMode     = [System.Drawing.Drawing2D.SmoothingMode]::AntiAlias
    $g.TextRenderingHint = [System.Drawing.Text.TextRenderingHint]::ClearTypeGridFit
    $g.InterpolationMode = [System.Drawing.Drawing2D.InterpolationMode]::HighQualityBicubic
    $g.PixelOffsetMode   = [System.Drawing.Drawing2D.PixelOffsetMode]::HighQuality
    $g.CompositingQuality = [System.Drawing.Drawing2D.CompositingQuality]::HighQuality
    $g.Clear([System.Drawing.Color]::White)
    return @{ bmp = $bmp; g = $g }
}

if (-not (Test-Path -LiteralPath $Icon)) {
    Write-Error "No existe el icono: $Icon"
    exit 1
}
$iconPath = (Resolve-Path -LiteralPath $Icon).Path
$logo = Get-IconBitmap $iconPath 256

try {
    foreach ($out in @($OutWizard, $OutSmall)) {
        $dir = Split-Path -Parent $out
        if ($dir -and -not (Test-Path -LiteralPath $dir)) {
            New-Item -ItemType Directory -Path $dir -Force | Out-Null
        }
    }

    # Inno exige 164x314 para WizardImageFile y 55x55 para WizardSmallImageFile.
    $big = New-Canvas 164 314
    try {
        $big.g.DrawImage($logo, [System.Drawing.Rectangle]::new(22, 46, 120, 120))
        $font = New-Object System.Drawing.Font("Segoe UI", 16, [System.Drawing.FontStyle]::Bold, [System.Drawing.GraphicsUnit]::Point)
        $brush = New-Object System.Drawing.SolidBrush([System.Drawing.Color]::FromArgb(32, 32, 32))
        try {
            $big.g.DrawString("Compass Go", $font, $brush, [single]0, [single]178)
        } finally {
            $font.Dispose()
            $brush.Dispose()
        }
        $big.bmp.Save($OutWizard, [System.Drawing.Imaging.ImageFormat]::Bmp)
    } finally {
        $big.g.Dispose()
        $big.bmp.Dispose()
    }

    $small = New-Canvas 55 55
    try {
        # Inno usa el color de la esquina superior izquierda como mascara de
        # transparencia: con fondo blanco el logo recortado queda limpio.
        $small.g.DrawImage($logo, [System.Drawing.Rectangle]::new(4, 4, 47, 47))
        $small.bmp.Save($OutSmall, [System.Drawing.Imaging.ImageFormat]::Bmp)
    } finally {
        $small.g.Dispose()
        $small.bmp.Dispose()
    }
} finally {
    $logo.Dispose()
}

Write-Output "Imagenes del asistente generadas: $OutWizard, $OutSmall"
