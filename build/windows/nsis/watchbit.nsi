; Watchbit Windows installer (per-user, no administrator rights required).
; Built with NSIS 3:
;   makensis -DPRODUCT_VERSION=0.3.0 -DSOURCE_DIR=..\..\..\bin\zip -DOUT_FILE=..\..\..\bin\release\Watchbit-0.3.0-windows-amd64-setup.exe build\windows\nsis\watchbit.nsi

Unicode True
ManifestDPIAware true
SetCompressor /SOLID lzma

!include "MUI2.nsh"
!include "FileFunc.nsh"
!include "LogicLib.nsh"

!ifndef PRODUCT_VERSION
  !define PRODUCT_VERSION "0.3.0"
!endif
!ifndef SOURCE_DIR
  !define SOURCE_DIR "..\..\..\bin\zip"
!endif
!ifndef OUT_FILE
  !define OUT_FILE "..\..\..\bin\release\Watchbit-${PRODUCT_VERSION}-windows-amd64-setup.exe"
!endif

!define APP_NAME "Watchbit"
!define APP_PUBLISHER "Muhammad Salah"
!define APP_URL "https://github.com/Salahovich/watchbit"
!define APP_EXE "watchbit.exe"
!define UNINST_EXE "Uninstall Watchbit.exe"
!define UNINST_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP_NAME}"
!define RUN_KEY "Software\Microsoft\Windows\CurrentVersion\Run"
!define APPROVED_KEY "Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run"

Name "${APP_NAME} ${PRODUCT_VERSION}"
OutFile "${OUT_FILE}"
InstallDir "$LOCALAPPDATA\Programs\${APP_NAME}"
InstallDirRegKey HKCU "${UNINST_KEY}" "InstallLocation"
RequestExecutionLevel user
ShowInstDetails nevershow
ShowUninstDetails nevershow

!define MUI_ICON "..\icon.ico"
!define MUI_UNICON "..\icon.ico"
!define MUI_ABORTWARNING
!define MUI_FINISHPAGE_NOAUTOCLOSE
!define MUI_FINISHPAGE_RUN "$INSTDIR\${APP_EXE}"
!define MUI_FINISHPAGE_RUN_TEXT "Launch ${APP_NAME}"

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_UNPAGE_FINISH

!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "Arabic"

VIProductVersion "${PRODUCT_VERSION}.0"
VIAddVersionKey /LANG=${LANG_ENGLISH} "ProductName" "${APP_NAME}"
VIAddVersionKey /LANG=${LANG_ENGLISH} "CompanyName" "${APP_PUBLISHER}"
VIAddVersionKey /LANG=${LANG_ENGLISH} "FileDescription" "${APP_NAME} Installer"
VIAddVersionKey /LANG=${LANG_ENGLISH} "FileVersion" "${PRODUCT_VERSION}.0"
VIAddVersionKey /LANG=${LANG_ENGLISH} "ProductVersion" "${PRODUCT_VERSION}"
VIAddVersionKey /LANG=${LANG_ENGLISH} "LegalCopyright" "(c) 2026 ${APP_PUBLISHER}"

Function StopRunning
  nsExec::ExecToStack 'taskkill /F /IM "${APP_EXE}"'
  Pop $0
  Pop $1
  ${If} $0 == 0
    Sleep 500
  ${EndIf}
FunctionEnd

Function un.StopRunning
  nsExec::ExecToStack 'taskkill /F /IM "${APP_EXE}"'
  Pop $0
  Pop $1
  ${If} $0 == 0
    Sleep 500
  ${EndIf}
FunctionEnd

Section "!${APP_NAME}" SecApp
  SectionIn RO

  Call StopRunning

  SetOutPath "$INSTDIR"
  File "${SOURCE_DIR}\${APP_EXE}"
  File "${SOURCE_DIR}\LICENSE.txt"
  File "${SOURCE_DIR}\PawnIO-modules.md"
  File "${SOURCE_DIR}\PawnIO-modules-LICENSE.txt"
  File "${SOURCE_DIR}\font-dm-sans-LICENSE.txt"
  File "${SOURCE_DIR}\font-readex-pro-LICENSE.txt"

  WriteUninstaller "$INSTDIR\${UNINST_EXE}"

  ; Keep existing "Start with Windows" choice pointing at the installed path on upgrades.
  ReadRegStr $0 HKCU "${RUN_KEY}" "${APP_NAME}"
  ${If} $0 != ""
    WriteRegStr HKCU "${RUN_KEY}" "${APP_NAME}" '"$INSTDIR\${APP_EXE}" --hidden'
  ${EndIf}

  ; Register in Windows Settings -> Apps -> Installed apps.
  ${GetSize} "$INSTDIR" "/S=0K" $0 $1 $2
  IntFmt $0 "0x%08X" $0
  WriteRegStr HKCU "${UNINST_KEY}" "DisplayName" "${APP_NAME}"
  WriteRegStr HKCU "${UNINST_KEY}" "DisplayVersion" "${PRODUCT_VERSION}"
  WriteRegStr HKCU "${UNINST_KEY}" "Publisher" "${APP_PUBLISHER}"
  WriteRegStr HKCU "${UNINST_KEY}" "URLInfoAbout" "${APP_URL}"
  WriteRegStr HKCU "${UNINST_KEY}" "DisplayIcon" "$INSTDIR\${APP_EXE},0"
  WriteRegStr HKCU "${UNINST_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINST_KEY}" "UninstallString" '"$INSTDIR\${UNINST_EXE}"'
  WriteRegStr HKCU "${UNINST_KEY}" "QuietUninstallString" '"$INSTDIR\${UNINST_EXE}" /S'
  WriteRegDWORD HKCU "${UNINST_KEY}" "EstimatedSize" "$0"
  WriteRegDWORD HKCU "${UNINST_KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINST_KEY}" "NoRepair" 1

  ; Relaunch Watchbit when invoked silently with /S /OPEN (Restart now).
  IfSilent 0 no_open
    ${GetParameters} $0
    ClearErrors
    ${GetOptions} $0 "/OPEN" $1
    IfErrors no_open
      Exec '"$INSTDIR\${APP_EXE}"'
  no_open:
SectionEnd

Section "Start Menu shortcut" SecStartMenu
  CreateShortcut "$SMPROGRAMS\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}" "" "$INSTDIR\${APP_EXE}" 0
SectionEnd

Section "Desktop shortcut" SecDesktop
  CreateShortcut "$DESKTOP\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}" "" "$INSTDIR\${APP_EXE}" 0
SectionEnd

!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
  !insertmacro MUI_DESCRIPTION_TEXT ${SecApp} "Install ${APP_NAME} and its licences."
  !insertmacro MUI_DESCRIPTION_TEXT ${SecStartMenu} "Add ${APP_NAME} to the Start Menu."
  !insertmacro MUI_DESCRIPTION_TEXT ${SecDesktop} "Add a ${APP_NAME} shortcut to the Desktop."
!insertmacro MUI_FUNCTION_DESCRIPTION_END

Section "Uninstall"
  Call un.StopRunning

  Delete "$SMPROGRAMS\${APP_NAME}.lnk"
  Delete "$DESKTOP\${APP_NAME}.lnk"

  Delete "$INSTDIR\${APP_EXE}"
  Delete "$INSTDIR\LICENSE.txt"
  Delete "$INSTDIR\PawnIO-modules.md"
  Delete "$INSTDIR\PawnIO-modules-LICENSE.txt"
  Delete "$INSTDIR\font-dm-sans-LICENSE.txt"
  Delete "$INSTDIR\font-readex-pro-LICENSE.txt"
  Delete "$INSTDIR\${UNINST_EXE}"
  RMDir "$INSTDIR"

  DeleteRegValue HKCU "${RUN_KEY}" "${APP_NAME}"
  DeleteRegValue HKCU "${APPROVED_KEY}" "${APP_NAME}"
  DeleteRegKey HKCU "${UNINST_KEY}"

  IfSilent keep_data
  MessageBox MB_YESNO|MB_ICONQUESTION "Also remove Watchbit settings and timeline history?" IDNO keep_data
    RMDir /r "$APPDATA\${APP_NAME}"
    RMDir /r "$LOCALAPPDATA\${APP_NAME}"
  keep_data:
SectionEnd
