; Instalator „Debloat Pro by Paker” – NSIS 3, kodowanie UTF-8
Unicode true
ManifestDPIAware true
!define APPNAME "Debloat Pro by Paker"
!define EXE "Debloat Pro by Paker.exe"
!ifndef VERSION
  !define VERSION "1.0.1"
!endif
!ifndef SRCDIR
  !define SRCDIR "dist\win-unpacked"
!endif
!define UNINSTKEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\PakerDebloatPro"

OutFile "DebloatPro-Setup-${VERSION}.exe"
InstallDir "$PROGRAMFILES64\Debloat Pro by Paker"
InstallDirRegKey HKLM "${UNINSTKEY}" "InstallLocation"
RequestExecutionLevel admin
SetCompressor /SOLID lzma
SetCompressorDictSize 64
VIProductVersion "${VERSION}.0"
VIAddVersionKey "ProductName" "${APPNAME}"
VIAddVersionKey "FileDescription" "Instalator ${APPNAME}"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" "Copyright © 2026 PakerSoft (pakersoft.com) – licencja GPL v3"
VIAddVersionKey "CompanyName" "Paker"

!include "MUI2.nsh"
!include "x64.nsh"
!include "FileFunc.nsh"
!include "LogicLib.nsh"
!include "nsDialogs.nsh"
!include "skroty.nsh"

!define MUI_ICON "icon.ico"
!define MUI_UNICON "icon.ico"
!define MUI_WELCOMEFINISHPAGE_BITMAP "welcome.bmp"
!define MUI_UNWELCOMEFINISHPAGE_BITMAP "welcome.bmp"
!define MUI_HEADERIMAGE
!define MUI_HEADERIMAGE_RIGHT
!define MUI_HEADERIMAGE_BITMAP "header.bmp"
!define MUI_ABORTWARNING
!define MUI_LANGDLL_REGISTRY_ROOT "HKLM"
!define MUI_LANGDLL_REGISTRY_KEY "Software\Paker\DebloatPro"
!define MUI_LANGDLL_REGISTRY_VALUENAME "InstallerLanguage"

!define MUI_WELCOMEPAGE_TITLE "$(T_WELCOME)"
!define MUI_WELCOMEPAGE_TEXT "$(T_WELCOME_TEXT)"

!define MUI_PAGE_CUSTOMFUNCTION_SHOW WelcomeAnimShow
!define MUI_PAGE_CUSTOMFUNCTION_LEAVE WelcomeAnimLeave
!insertmacro MUI_PAGE_WELCOME
Page custom LangPageShow LangPageLeave

; ───── animowany ekran powitalny (4 klatki, kolejność tam i z powrotem) ─────
Var AnimIdx
Var AnimImg
Function WelcomeAnimShow
  InitPluginsDir
  File "/oname=$PLUGINSDIR\wa1.bmp" "welcome-1.bmp"
  File "/oname=$PLUGINSDIR\wa2.bmp" "welcome-2.bmp"
  File "/oname=$PLUGINSDIR\wa3.bmp" "welcome-3.bmp"
  File "/oname=$PLUGINSDIR\wa4.bmp" "welcome-4.bmp"
  StrCpy $AnimIdx 0
  StrCpy $AnimImg ""
  ; Play only when Windows allows client-area animation.
  Push $0
  Push $1
  System::Call 'user32::SystemParametersInfoW(i 0x1042, i 0, *i .r0, i 0)i.r1'
  ${If} $1 != 0
  ${AndIf} $0 != 0
    ${NSD_CreateTimer} WelcomeAnimTick 200
  ${EndIf}
  Pop $1
  Pop $0
FunctionEnd
Function WelcomeAnimTick
  Push $0
  IntOp $AnimIdx $AnimIdx + 1
  ${If} $AnimIdx >= 6
    ${NSD_KillTimer} WelcomeAnimTick
    StrCpy $AnimIdx 0
  ${EndIf}
  ${If} $AnimIdx > 3
    IntOp $0 7 - $AnimIdx
  ${Else}
    IntOp $0 $AnimIdx + 1
  ${EndIf}
  ${If} $AnimImg != ""
    ${NSD_FreeImage} $AnimImg
  ${EndIf}
  ${NSD_SetStretchedImage} $mui.WelcomePage.Image "$PLUGINSDIR\wa$0.bmp" $AnimImg
  Pop $0
FunctionEnd
Function WelcomeAnimLeave
  ${NSD_KillTimer} WelcomeAnimTick
FunctionEnd

!insertmacro MUI_PAGE_LICENSE "license.txt"
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES

!define MUI_FINISHPAGE_TITLE "$(T_FINISH)"
!define MUI_FINISHPAGE_TEXT "$(T_FINISH_TEXT)"
!define MUI_FINISHPAGE_RUN ""
!define MUI_FINISHPAGE_RUN_TEXT "$(T_RUN)"
!define MUI_FINISHPAGE_RUN_FUNCTION RunAsUser
!define MUI_PAGE_CUSTOMFUNCTION_SHOW FinishImgShow
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!define LP_FULL
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "Polish"
!insertmacro MUI_LANGUAGE "German"
!insertmacro MUI_LANGUAGE "French"
!insertmacro MUI_LANGUAGE "Spanish"
!insertmacro MUI_LANGUAGE "Italian"
!insertmacro MUI_LANGUAGE "PortugueseBR"
!insertmacro MUI_LANGUAGE "Dutch"
!insertmacro MUI_LANGUAGE "Czech"
!insertmacro MUI_LANGUAGE "Slovak"
!insertmacro MUI_LANGUAGE "Ukrainian"
!insertmacro MUI_LANGUAGE "Russian"
!insertmacro MUI_LANGUAGE "Turkish"
!insertmacro MUI_LANGUAGE "SimpChinese"
!include "langpage.nsh"
!insertmacro MUI_RESERVEFILE_LANGDLL

LangString APPTITLE ${LANG_POLISH} "Debloat Pro na Androida by Paker"
LangString T_WELCOME ${LANG_POLISH} "Debloat Pro na Androida by Paker"
LangString T_WELCOME_TEXT ${LANG_POLISH} "Usunie reklamy i zbędne aplikacje z Androida.$\r$\n$\r$\nTelefon podłączysz kablem, telewizor przez Wi-Fi. Najpierw zrobisz kopię zdjęć, kontaktów, SMS-ów, aplikacji i WhatsAppa. Zmiany można cofnąć."
LangString T_FINISH_TEXT ${LANG_POLISH} "Debloat Pro na Androida by Paker.$\r$\n$\r$\nPodłącz telefon kablem."
LangString T_RUN ${LANG_POLISH} "Uruchom Debloat Pro na Androida by Paker"
LangString M_SHORTCUT ${LANG_POLISH} "odchudza Androida przez USB"
LangString APPTITLE ${LANG_ENGLISH} "Debloat Pro for Android by Paker"
LangString T_WELCOME ${LANG_ENGLISH} "Debloat Pro for Android by Paker"
LangString T_WELCOME_TEXT ${LANG_ENGLISH} "Removes ads and unneeded apps from Android.$\r$\n$\r$\nConnect a phone by cable or a TV over Wi-Fi. First back up photos, contacts, SMS, apps and WhatsApp. Changes can be undone."
LangString T_FINISH_TEXT ${LANG_ENGLISH} "Debloat Pro for Android by Paker.$\r$\n$\r$\nConnect your phone with a cable."
LangString T_RUN ${LANG_ENGLISH} "Run Debloat Pro for Android by Paker"
LangString M_SHORTCUT ${LANG_ENGLISH} "debloats Android over USB"
LangString APPTITLE ${LANG_GERMAN} "Debloat Pro für Android by Paker"
LangString T_WELCOME ${LANG_GERMAN} "Debloat Pro für Android by Paker"
LangString T_WELCOME_TEXT ${LANG_GERMAN} "Entfernt Werbung und überflüssige Apps von Android.$\r$\n$\r$\nHandy per Kabel, Fernseher über WLAN verbinden. Vorher Fotos, Kontakte, SMS, Apps und WhatsApp sichern. Änderungen lassen sich rückgängig machen."
LangString T_FINISH_TEXT ${LANG_GERMAN} "Debloat Pro für Android by Paker.$\r$\n$\r$\nVerbinde dein Handy per Kabel."
LangString T_RUN ${LANG_GERMAN} "Debloat Pro für Android by Paker starten"
LangString M_SHORTCUT ${LANG_GERMAN} "entschlackt Android per USB"
LangString APPTITLE ${LANG_FRENCH} "Debloat Pro pour Android by Paker"
LangString T_WELCOME ${LANG_FRENCH} "Debloat Pro pour Android by Paker"
LangString T_WELCOME_TEXT ${LANG_FRENCH} "Supprime les pubs et les applis inutiles d’Android.$\r$\n$\r$\nTéléphone par câble, téléviseur par Wi-Fi. Sauvegardez d’abord photos, contacts, SMS, applis et WhatsApp. Les changements sont réversibles."
LangString T_FINISH_TEXT ${LANG_FRENCH} "Debloat Pro pour Android by Paker.$\r$\n$\r$\nBranchez le téléphone avec un câble."
LangString T_RUN ${LANG_FRENCH} "Lancer Debloat Pro pour Android by Paker"
LangString M_SHORTCUT ${LANG_FRENCH} "allège Android par USB"
LangString APPTITLE ${LANG_SPANISH} "Debloat Pro para Android by Paker"
LangString T_WELCOME ${LANG_SPANISH} "Debloat Pro para Android by Paker"
LangString T_WELCOME_TEXT ${LANG_SPANISH} "Quita anuncios y apps innecesarias de Android.$\r$\n$\r$\nConecta el móvil por cable o el televisor por Wi-Fi. Antes haz copia de fotos, contactos, SMS, apps y WhatsApp. Los cambios se pueden deshacer."
LangString T_FINISH_TEXT ${LANG_SPANISH} "Debloat Pro para Android by Paker.$\r$\n$\r$\nConecta el móvil con un cable."
LangString T_RUN ${LANG_SPANISH} "Ejecutar Debloat Pro para Android by Paker"
LangString M_SHORTCUT ${LANG_SPANISH} "aligera Android por USB"
LangString APPTITLE ${LANG_ITALIAN} "Debloat Pro per Android by Paker"
LangString T_WELCOME ${LANG_ITALIAN} "Debloat Pro per Android by Paker"
LangString T_WELCOME_TEXT ${LANG_ITALIAN} "Rimuove pubblicità e app inutili da Android.$\r$\n$\r$\nCollega il telefono con il cavo o la TV via Wi-Fi. Prima salva foto, contatti, SMS, app e WhatsApp. Le modifiche si possono annullare."
LangString T_FINISH_TEXT ${LANG_ITALIAN} "Debloat Pro per Android by Paker.$\r$\n$\r$\nCollega il telefono con il cavo."
LangString T_RUN ${LANG_ITALIAN} "Avvia Debloat Pro per Android by Paker"
LangString M_SHORTCUT ${LANG_ITALIAN} "alleggerisce Android via USB"
LangString APPTITLE ${LANG_PORTUGUESEBR} "Debloat Pro para Android by Paker"
LangString T_WELCOME ${LANG_PORTUGUESEBR} "Debloat Pro para Android by Paker"
LangString T_WELCOME_TEXT ${LANG_PORTUGUESEBR} "Remove anúncios e apps desnecessários do Android.$\r$\n$\r$\nConecte o celular por cabo ou a TV por Wi-Fi. Antes, faça backup de fotos, contatos, SMS, apps e WhatsApp. As alterações podem ser desfeitas."
LangString T_FINISH_TEXT ${LANG_PORTUGUESEBR} "Debloat Pro para Android by Paker.$\r$\n$\r$\nLigue o telemóvel com um cabo."
LangString T_RUN ${LANG_PORTUGUESEBR} "Executar Debloat Pro para Android by Paker"
LangString M_SHORTCUT ${LANG_PORTUGUESEBR} "limpa o Android por USB"
LangString APPTITLE ${LANG_DUTCH} "Debloat Pro voor Android by Paker"
LangString T_WELCOME ${LANG_DUTCH} "Debloat Pro voor Android by Paker"
LangString T_WELCOME_TEXT ${LANG_DUTCH} "Verwijdert advertenties en overbodige apps van Android.$\r$\n$\r$\nSluit een telefoon aan met een kabel of een tv via wifi. Maak eerst een back-up van foto’s, contacten, sms, apps en WhatsApp. Wijzigingen kun je ongedaan maken."
LangString T_FINISH_TEXT ${LANG_DUTCH} "Debloat Pro voor Android by Paker.$\r$\n$\r$\nSluit je telefoon aan met een kabel."
LangString T_RUN ${LANG_DUTCH} "Debloat Pro voor Android by Paker starten"
LangString M_SHORTCUT ${LANG_DUTCH} "ontdoet Android via usb van overbodige apps"
LangString APPTITLE ${LANG_CZECH} "Debloat Pro pro Android by Paker"
LangString T_WELCOME ${LANG_CZECH} "Debloat Pro pro Android by Paker"
LangString T_WELCOME_TEXT ${LANG_CZECH} "Odstraní reklamy a zbytečné aplikace z Androidu.$\r$\n$\r$\nTelefon připojíte kabelem, televizi přes Wi-Fi. Nejdřív zálohujte fotky, kontakty, SMS, aplikace a WhatsApp. Změny lze vrátit."
LangString T_FINISH_TEXT ${LANG_CZECH} "Debloat Pro pro Android by Paker.$\r$\n$\r$\nPřipojte telefon kabelem."
LangString T_RUN ${LANG_CZECH} "Spustit Debloat Pro pro Android by Paker"
LangString M_SHORTCUT ${LANG_CZECH} "odlehčí Android přes USB"
LangString APPTITLE ${LANG_SLOVAK} "Debloat Pro pre Android by Paker"
LangString T_WELCOME ${LANG_SLOVAK} "Debloat Pro pre Android by Paker"
LangString T_WELCOME_TEXT ${LANG_SLOVAK} "Odstráni reklamy a zbytočné aplikácie z Androidu.$\r$\n$\r$\nTelefón pripojíte káblom, televízor cez Wi-Fi. Najprv zálohujte fotky, kontakty, SMS, aplikácie a WhatsApp. Zmeny sa dajú vrátiť."
LangString T_FINISH_TEXT ${LANG_SLOVAK} "Debloat Pro pre Android by Paker.$\r$\n$\r$\nPripojte telefón káblom."
LangString T_RUN ${LANG_SLOVAK} "Spustiť Debloat Pro pre Android by Paker"
LangString M_SHORTCUT ${LANG_SLOVAK} "odľahčí Android cez USB"
LangString APPTITLE ${LANG_UKRAINIAN} "Debloat Pro для Android by Paker"
LangString T_WELCOME ${LANG_UKRAINIAN} "Debloat Pro для Android by Paker"
LangString T_WELCOME_TEXT ${LANG_UKRAINIAN} "Видалить рекламу й зайві програми з Android.$\r$\n$\r$\nТелефон під’єднайте кабелем, телевізор – через Wi-Fi. Спершу збережіть фото, контакти, SMS, програми та WhatsApp. Зміни можна скасувати."
LangString T_FINISH_TEXT ${LANG_UKRAINIAN} "Debloat Pro для Android by Paker.$\r$\n$\r$\nПід’єднайте телефон кабелем."
LangString T_RUN ${LANG_UKRAINIAN} "Запустити Debloat Pro для Android by Paker"
LangString M_SHORTCUT ${LANG_UKRAINIAN} "полегшує Android через USB"
LangString APPTITLE ${LANG_RUSSIAN} "Debloat Pro для Android by Paker"
LangString T_WELCOME ${LANG_RUSSIAN} "Debloat Pro для Android by Paker"
LangString T_WELCOME_TEXT ${LANG_RUSSIAN} "Удалит рекламу и лишние приложения с Android.$\r$\n$\r$\nТелефон подключается кабелем, телевизор – по Wi-Fi. Сначала сохраните фото, контакты, SMS, приложения и WhatsApp. Изменения можно отменить."
LangString T_FINISH_TEXT ${LANG_RUSSIAN} "Debloat Pro для Android by Paker.$\r$\n$\r$\nПодключите телефон кабелем."
LangString T_RUN ${LANG_RUSSIAN} "Запустить Debloat Pro для Android by Paker"
LangString M_SHORTCUT ${LANG_RUSSIAN} "облегчает Android через USB"
LangString APPTITLE ${LANG_TURKISH} "Android için Debloat Pro by Paker"
LangString T_WELCOME ${LANG_TURKISH} "Android için Debloat Pro by Paker"
LangString T_WELCOME_TEXT ${LANG_TURKISH} "Android’deki reklamları ve gereksiz uygulamaları kaldırır.$\r$\n$\r$\nTelefonu kabloyla, televizyonu Wi-Fi ile bağlayın. Önce fotoğrafları, kişileri, SMS’leri, uygulamaları ve WhatsApp’ı yedekleyin. Değişiklikler geri alınabilir."
LangString T_FINISH_TEXT ${LANG_TURKISH} "Android için Debloat Pro by Paker.$\r$\n$\r$\nTelefonu kabloyla bağlayın."
LangString T_RUN ${LANG_TURKISH} "Android için Debloat Pro by Paker uygulamasını çalıştır"
LangString M_SHORTCUT ${LANG_TURKISH} "Android’i USB ile sadeleştirir"
LangString APPTITLE ${LANG_SIMPCHINESE} "Android 精简专家 by Paker"
LangString T_WELCOME ${LANG_SIMPCHINESE} "Android 精简专家 by Paker"
LangString T_WELCOME_TEXT ${LANG_SIMPCHINESE} "移除 Android 上的广告和多余应用。$\r$\n$\r$\n手机用数据线连接，电视通过 Wi-Fi 连接。请先备份照片、联系人、短信、应用和 WhatsApp。更改可以撤销。"
LangString T_FINISH_TEXT ${LANG_SIMPCHINESE} "Android 精简专家 by Paker.$\r$\n$\r$\n用数据线连接手机."
LangString T_RUN ${LANG_SIMPCHINESE} "运行 Android 精简专家 by Paker"
LangString M_SHORTCUT ${LANG_SIMPCHINESE} "通过 USB 精简 Android"
Name "$(APPTITLE)"
BrandingText "$(APPTITLE) ${VERSION}"
LangString T_FINISH ${LANG_POLISH} "Gotowe"
LangString T_FINISH ${LANG_ENGLISH} "Done"
LangString M_X64 ${LANG_POLISH} "Ten program wymaga 64-bitowego Windows 10 lub 11."
LangString M_X64 ${LANG_ENGLISH} "This program requires 64-bit Windows 10 or 11."

LangString T_FINISH ${LANG_GERMAN} "Fertig"
LangString M_X64 ${LANG_GERMAN} "Dieses Programm benötigt Windows 10 oder 11 (64 Bit)."
LangString T_FINISH ${LANG_FRENCH} "Terminé"
LangString M_X64 ${LANG_FRENCH} "Ce programme nécessite Windows 10 ou 11 en 64 bits."
LangString T_FINISH ${LANG_SPANISH} "Listo"
LangString M_X64 ${LANG_SPANISH} "Este programa requiere Windows 10 u 11 de 64 bits."
LangString T_FINISH ${LANG_ITALIAN} "Fine"
LangString M_X64 ${LANG_ITALIAN} "Questo programma richiede Windows 10 o 11 a 64 bit."
LangString T_FINISH ${LANG_PORTUGUESEBR} "Concluído"
LangString M_X64 ${LANG_PORTUGUESEBR} "Este programa requer Windows 10 ou 11 de 64 bits."
LangString T_FINISH ${LANG_DUTCH} "Klaar"
LangString M_X64 ${LANG_DUTCH} "Dit programma vereist 64-bits Windows 10 of 11."
LangString T_FINISH ${LANG_CZECH} "Hotovo"
LangString M_X64 ${LANG_CZECH} "Tento program vyžaduje 64bitový Windows 10 nebo 11."
LangString T_FINISH ${LANG_SLOVAK} "Hotovo"
LangString M_X64 ${LANG_SLOVAK} "Tento program vyžaduje 64-bitový Windows 10 alebo 11."
LangString T_FINISH ${LANG_UKRAINIAN} "Готово"
LangString M_X64 ${LANG_UKRAINIAN} "Для програми потрібна 64-бітна Windows 10 або 11."
LangString T_FINISH ${LANG_RUSSIAN} "Готово"
LangString M_X64 ${LANG_RUSSIAN} "Для программы нужна 64-разрядная Windows 10 или 11."
LangString T_FINISH ${LANG_TURKISH} "Bitti"
LangString M_X64 ${LANG_TURKISH} "Bu program 64 bit Windows 10 veya 11 gerektirir."
LangString T_FINISH ${LANG_SIMPCHINESE} "完成"
LangString M_X64 ${LANG_SIMPCHINESE} "本程序需要 64 位 Windows 10 或 11。"

; Uruchomienie programu na koncie użytkownika (bez uprawnień administratora) – przez Eksploratora.
Function RunAsUser
  Exec '"$WINDIR\explorer.exe" "$INSTDIR\${EXE}"'
FunctionEnd

Var FinImg
Function FinishImgShow
  InitPluginsDir
  File "/oname=$PLUGINSDIR\fin.bmp" "welcome.bmp"
  ${NSD_SetStretchedImage} $mui.FinishPage.Image "$PLUGINSDIR\fin.bmp" $FinImg
FunctionEnd

Section "Program" SecMain
  SectionIn RO
  SetShellVarContext all
  ; zamknij działającą wersję (aktualizacja)
  nsExec::Exec 'taskkill /im "${EXE}" /f'
  nsExec::Exec 'taskkill /im "PakerTvAdb.exe" /f'
  Sleep 400
  ; folder instalacji zawsze kończy się na „Debloat Pro by Paker” – odinstalowanie nie usunie cudzych plików
  ${GetFileName} "$INSTDIR" $0
  ${If} $0 != "Debloat Pro by Paker"
    StrCpy $INSTDIR "$INSTDIR\Debloat Pro by Paker"
  ${EndIf}
  SetOutPath "$INSTDIR"
  Delete "$DESKTOP\Debloat Pro by Paker.lnk"
  File /r /x "*.pdb" "${SRCDIR}\*.*"
  File "license.txt"
  WriteUninstaller "$INSTDIR\Odinstaluj.exe"

  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\App Paths\${EXE}" "" "$INSTDIR\${EXE}"
  Delete "$SMPROGRAMS\Debloat Pro na Androida by Paker.lnk"
  Delete "$SMPROGRAMS\Debloat Pro for Android by Paker.lnk"
  Delete "$SMPROGRAMS\Debloat Pro für Android by Paker.lnk"
  Delete "$SMPROGRAMS\Debloat Pro pour Android by Paker.lnk"
  Delete "$SMPROGRAMS\Debloat Pro para Android by Paker.lnk"
  Delete "$SMPROGRAMS\Debloat Pro per Android by Paker.lnk"
  Delete "$SMPROGRAMS\Debloat Pro voor Android by Paker.lnk"
  Delete "$SMPROGRAMS\Debloat Pro pro Android by Paker.lnk"
  Delete "$SMPROGRAMS\Debloat Pro pre Android by Paker.lnk"
  Delete "$SMPROGRAMS\Debloat Pro для Android by Paker.lnk"
  Delete "$SMPROGRAMS\Android için Debloat Pro by Paker.lnk"
  Delete "$SMPROGRAMS\Android 精简专家 by Paker.lnk"
  CreateShortCut "$SMPROGRAMS\$(APPTITLE).lnk" "$INSTDIR\${EXE}" "" "$INSTDIR\${EXE}" 0 SW_SHOWNORMAL "" "$(M_SHORTCUT)"

  WriteRegStr HKLM "${UNINSTKEY}" "DisplayName" "$(APPTITLE)"
  WriteRegStr HKLM "${UNINSTKEY}" "DisplayIcon" "$INSTDIR\${EXE},0"
  WriteRegStr HKLM "${UNINSTKEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKLM "${UNINSTKEY}" "Publisher" "pakersoft.com"
  WriteRegStr HKLM "${UNINSTKEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKLM "${UNINSTKEY}" "UninstallString" '"$INSTDIR\Odinstaluj.exe"'
  WriteRegStr HKLM "${UNINSTKEY}" "QuietUninstallString" '"$INSTDIR\Odinstaluj.exe" /S'
  WriteRegDWORD HKLM "${UNINSTKEY}" "NoModify" 1
  WriteRegDWORD HKLM "${UNINSTKEY}" "NoRepair" 1
  ${GetSize} "$INSTDIR" "/S=0K" $0 $1 $2
  WriteRegDWORD HKLM "${UNINSTKEY}" "EstimatedSize" "$0"

  System::Call 'shell32::SHChangeNotify(i 0x08000000, i 0, p 0, p 0)'
SectionEnd

; po cichej aktualizacji z programu (/S /RUN) – uruchom nową wersję na koncie użytkownika
Function .onInstSuccess
  ${GetParameters} $R0
  ClearErrors
  ${GetOptions} $R0 "/RUN" $R1
  ${IfNot} ${Errors}
    Exec '"$WINDIR\explorer.exe" "$INSTDIR\${EXE}"'
  ${EndIf}
FunctionEnd

Function .onInit
  Call LangParse
  ${IfNot} ${RunningX64}
    MessageBox MB_ICONSTOP "$(M_X64)"
    Abort
  ${EndIf}
  SetRegView 64
FunctionEnd

Function un.onInit
  !insertmacro MUI_UNGETLANGUAGE
  SetRegView 64
FunctionEnd

Section "Uninstall"
  SetShellVarContext all
  nsExec::Exec 'taskkill /im "${EXE}" /f'
  nsExec::Exec 'taskkill /im "PakerTvAdb.exe" /f'
  Sleep 300
  DeleteRegKey HKLM "Software\Microsoft\Windows\CurrentVersion\App Paths\${EXE}"
  DeleteRegKey HKLM "Software\Paker\DebloatPro"
  !insertmacro PakerUsunSkroty "$INSTDIR\${EXE}" all
  Delete "$SMPROGRAMS\Debloat Pro na Androida by Paker.lnk"
  Delete "$SMPROGRAMS\Debloat Pro for Android by Paker.lnk"
  Delete "$SMPROGRAMS\Debloat Pro für Android by Paker.lnk"
  Delete "$SMPROGRAMS\Debloat Pro pour Android by Paker.lnk"
  Delete "$SMPROGRAMS\Debloat Pro para Android by Paker.lnk"
  Delete "$SMPROGRAMS\Debloat Pro per Android by Paker.lnk"
  Delete "$SMPROGRAMS\Debloat Pro voor Android by Paker.lnk"
  Delete "$SMPROGRAMS\Debloat Pro pro Android by Paker.lnk"
  Delete "$SMPROGRAMS\Debloat Pro pre Android by Paker.lnk"
  Delete "$SMPROGRAMS\Debloat Pro для Android by Paker.lnk"
  Delete "$SMPROGRAMS\Android için Debloat Pro by Paker.lnk"
  Delete "$SMPROGRAMS\Android 精简专家 by Paker.lnk"
  !include "uninstall-files.nsh"
  Delete "$INSTDIR\Odinstaluj.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKLM "${UNINSTKEY}"
  System::Call 'shell32::SHChangeNotify(i 0x08000000, i 0, p 0, p 0)'
SectionEnd
