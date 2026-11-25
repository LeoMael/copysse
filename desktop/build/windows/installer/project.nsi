Unicode true

####
## Instalador NSIS de copysse (wails build -nsis; ver docs/EMPAQUETADO.md).
## Parte de la plantilla de Wails v2.17.0 con estos cambios:
##   - el ejecutable es copysse-desktop.exe (Wails lo llamaría copysse.exe,
##     que es el nombre de la CLI);
##   - instala también la CLI copysse.exe al lado (la app la busca ahí) y la
##     licencia (LICENSE.txt);
##   - la versión X.Y.Z sale de version.nsh, que escribe
##     scripts/package-windows.sh a partir de git describe (sin él, la de
##     wails.json);
##   - carpeta de instalación sin nombre de empresa y textos en español.
## wails_tools.nsh lo regenera Wails en cada build (no se edita).
####
!include /NONFATAL "version.nsh"

!define PRODUCT_EXECUTABLE "copysse-desktop.exe"
!define UNINST_KEY_NAME    "copysse"
!ifndef COPYSSE_CLI_BINARY
    !define COPYSSE_CLI_BINARY "..\..\bin\copysse.exe"
!endif
!define COPYSSE_LICENSE "..\..\..\..\LICENSE"

!include "wails_tools.nsh"

# La versión de estos dos tiene que tener cuatro partes.
VIProductVersion "${INFO_PRODUCTVERSION}.0"
VIFileVersion    "${INFO_PRODUCTVERSION}.0"

VIAddVersionKey "CompanyName"     "${INFO_COMPANYNAME}"
VIAddVersionKey "FileDescription" "Instalador de ${INFO_PRODUCTNAME}"
VIAddVersionKey "ProductVersion"  "${INFO_PRODUCTVERSION}"
VIAddVersionKey "FileVersion"     "${INFO_PRODUCTVERSION}"
VIAddVersionKey "LegalCopyright"  "${INFO_COPYRIGHT}"
VIAddVersionKey "ProductName"     "${INFO_PRODUCTNAME}"

# Nitidez en pantallas HiDPI.
ManifestDPIAware true

!include "MUI.nsh"

!define MUI_ICON "..\icon.ico"
!define MUI_UNICON "..\icon.ico"
!define MUI_FINISHPAGE_NOAUTOCLOSE
!define MUI_ABORTWARNING
# Sin "Ejecutar al terminar": con el instalador elevado la app arrancaría
# como administrador.

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "Spanish"

## Para firmar instalador y desinstalador (la ruta llega en %1):
#!uninstfinalize 'signtool --file "%1"'
#!finalize 'signtool --file "%1"'

Name "${INFO_PRODUCTNAME}"
OutFile "..\..\bin\${INFO_PROJECTNAME}-${ARCH}-installer.exe"
!ifdef WAILS_INSTALL_SCOPE
  !if "${WAILS_INSTALL_SCOPE}" == "user"
    InstallDir "$LOCALAPPDATA\Programs\${INFO_PRODUCTNAME}"
  !else
    InstallDir "$PROGRAMFILES64\${INFO_PRODUCTNAME}"
  !endif
!else
  InstallDir "$PROGRAMFILES64\${INFO_PRODUCTNAME}"
!endif
ShowInstDetails show

Function .onInit
   !insertmacro wails.checkArchitecture
FunctionEnd

Section
    !insertmacro wails.setShellContext

    !insertmacro wails.webview2runtime

    SetOutPath $INSTDIR

    !insertmacro wails.files
    File "/oname=copysse.exe" "${COPYSSE_CLI_BINARY}"
    File "/oname=LICENSE.txt" "${COPYSSE_LICENSE}"

    CreateShortcut "$SMPROGRAMS\${INFO_PRODUCTNAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"
    CreateShortCut "$DESKTOP\${INFO_PRODUCTNAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"

    !insertmacro wails.associateFiles
    !insertmacro wails.associateCustomProtocols

    !insertmacro wails.writeUninstaller
SectionEnd

Section "uninstall"
    !insertmacro wails.setShellContext

    RMDir /r "$AppData\${PRODUCT_EXECUTABLE}" # datos de WebView2

    RMDir /r $INSTDIR

    Delete "$SMPROGRAMS\${INFO_PRODUCTNAME}.lnk"
    Delete "$DESKTOP\${INFO_PRODUCTNAME}.lnk"

    !insertmacro wails.unassociateFiles
    !insertmacro wails.unassociateCustomProtocols

    !insertmacro wails.deleteUninstaller
SectionEnd
