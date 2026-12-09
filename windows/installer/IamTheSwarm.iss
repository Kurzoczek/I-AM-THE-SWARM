; Windows installer for I am THE SWARM (Inno Setup 6).
; Built by GitHub Actions:
;   ISCC /DAppVersion=0.7.1-beta.48 /DNumVersion=0.7.1.48 /DArch=x64 /DSrcDir=..\..\publish /O..\..\dist IamTheSwarm.iss
; Installs for the current user (no administrator rights), so the app can update itself.

#ifndef AppVersion
  #define AppVersion "0.0.0-dev"
#endif
#ifndef NumVersion
  #define NumVersion "0.0.0.0"
#endif
#ifndef Arch
  #define Arch "x64"
#endif
#ifndef SrcDir
  #define SrcDir "..\..\publish"
#endif

[Setup]
; the app keeps the installed version up to date under this key (TrayApp.UninstallKey)
AppId={{8F44FC78-C738-4ED3-A0D9-93842C49C7A6}
AppName=I am THE SWARM
AppVersion={#AppVersion}
AppVerName=I am THE SWARM {#AppVersion}
AppPublisher=Kurzoczek
AppPublisherURL=https://github.com/Kurzoczek/I-AM-THE-SWARM
AppSupportURL=https://github.com/Kurzoczek/I-AM-THE-SWARM/issues
AppUpdatesURL=https://github.com/Kurzoczek/I-AM-THE-SWARM/releases
VersionInfoVersion={#NumVersion}
DefaultDirName={autopf}\IamTheSwarm
DefaultGroupName=I am THE SWARM
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
OutputBaseFilename=IamTheSwarm-windows-{#Arch}-setup
SetupIconFile=..\IamTheSwarm\app.ico
UninstallDisplayIcon={app}\IamTheSwarm.exe
UninstallDisplayName=I am THE SWARM
Compression=lzma2/max
SolidCompression=yes
WizardStyle=modern
ShowLanguageDialog=auto
; a running app is closed before its files are replaced
CloseApplications=yes
RestartApplications=no
#if Arch == "x64"
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
#elif Arch == "arm64"
ArchitecturesAllowed=arm64
ArchitecturesInstallIn64BitMode=arm64
#endif

[Languages]
Name: "pl"; MessagesFile: "compiler:Languages\Polish.isl"
Name: "en"; MessagesFile: "compiler:Default.isl"
Name: "es"; MessagesFile: "compiler:Languages\Spanish.isl"
Name: "fr"; MessagesFile: "compiler:Languages\French.isl"
Name: "uk"; MessagesFile: "compiler:Languages\Ukrainian.isl"

[CustomMessages]
pl.AutostartTask=Uruchamiaj rój samoczynnie po zalogowaniu i połączeniu z siecią
en.AutostartTask=Start the swarm automatically after logon and network connection
es.AutostartTask=Iniciar el enjambre automáticamente al iniciar sesión y conectarse a la red
fr.AutostartTask=Démarrer l'essaim automatiquement à l'ouverture de session et à la connexion au réseau
uk.AutostartTask=Запускати рій автоматично після входу та підключення до мережі
pl.OpenPanel=Otwórz panel roju w przeglądarce
en.OpenPanel=Open the swarm panel in the browser
es.OpenPanel=Abrir el panel del enjambre en el navegador
fr.OpenPanel=Ouvrir le panneau de l'essaim dans le navigateur
uk.OpenPanel=Відкрити панель рою в браузері
pl.DataKept=Dane roju (ustawienia, modele, wyniki) zostały na dysku. Usuń je ręcznie, jeśli nie są już potrzebne:
en.DataKept=The swarm data (settings, models, results) stays on the disk. Delete it by hand if you no longer need it:
es.DataKept=Los datos del enjambre (ajustes, modelos, resultados) se quedan en el disco. Bórralos a mano si ya no los necesitas:
fr.DataKept=Les données de l'essaim (paramètres, modèles, résultats) restent sur le disque. Supprimez-les à la main si vous n'en avez plus besoin :
uk.DataKept=Дані рою (налаштування, моделі, результати) залишилися на диску. Видаліть їх вручну, якщо вони більше не потрібні:

[Tasks]
Name: "autostart"; Description: "{cm:AutostartTask}"
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked

[Files]
Source: "{#SrcDir}\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs

[Icons]
Name: "{group}\I am THE SWARM"; Filename: "{app}\IamTheSwarm.exe"
Name: "{group}\{cm:UninstallProgram,I am THE SWARM}"; Filename: "{uninstallexe}"
Name: "{autodesktop}\I am THE SWARM"; Filename: "{app}\IamTheSwarm.exe"; Tasks: desktopicon

[Registry]
; start with Windows (the app itself adds the "after connecting to a network" task)
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; ValueName: "IamTheSwarm"; ValueData: """{app}\IamTheSwarm.exe"" --autostart"; Tasks: autostart; Flags: uninsdeletevalue
; links iamtheswarm://join?… (swarm QR code) open the app
Root: HKCU; Subkey: "Software\Classes\iamtheswarm"; ValueType: string; ValueName: ""; ValueData: "URL:I am THE SWARM"; Flags: uninsdeletekey
Root: HKCU; Subkey: "Software\Classes\iamtheswarm"; ValueType: string; ValueName: "URL Protocol"; ValueData: ""
Root: HKCU; Subkey: "Software\Classes\iamtheswarm\shell\open\command"; ValueType: string; ValueName: ""; ValueData: """{app}\IamTheSwarm.exe"" ""%1"""

[Run]
Filename: "{app}\IamTheSwarm.exe"; Description: "{cm:OpenPanel}"; Flags: nowait postinstall skipifsilent

[UninstallRun]
; stop the app and everything it started (core, model engine)
Filename: "{sys}\taskkill.exe"; Parameters: "/F /T /IM IamTheSwarm.exe"; Flags: runhidden; RunOnceId: "StopApp"
Filename: "{sys}\schtasks.exe"; Parameters: "/Delete /TN ""IamTheSwarm-po-polaczeniu-z-siecia"" /F"; Flags: runhidden; RunOnceId: "DeleteNetworkTask"

[UninstallDelete]
; files the app writes next to itself while updating
Type: files; Name: "{app}\*.old"

[Code]
procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  DataDir: String;
begin
  if CurUninstallStep = usUninstall then
    // autostart may also have been switched on later from the tray menu
    RegDeleteValue(HKEY_CURRENT_USER, 'Software\Microsoft\Windows\CurrentVersion\Run', 'IamTheSwarm');
  if CurUninstallStep = usPostUninstall then
  begin
    DataDir := ExpandConstant('{localappdata}\IamTheSwarm');
    if DirExists(DataDir) and not UninstallSilent then
      MsgBox(CustomMessage('DataKept') + #13#10#13#10 + DataDir, mbInformation, MB_OK);
  end;
end;
