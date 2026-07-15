' Anime Collection - Silent Startup Script
' This file is called by start.bat or Windows auto-start

Set WshShell = CreateObject("WScript.Shell")
Set fso = CreateObject("Scripting.FileSystemObject")

scriptDir = fso.GetParentFolderName(WScript.ScriptFullName)
exePath = scriptDir & "\mal.exe"

If Not fso.FileExists(exePath) Then
    MsgBox "mal.exe not found. Please make sure it is in: " & scriptDir, 48, "Anime Collection - Error"
    WScript.Quit 1
End If

' Start the exe silently (window hidden)
WshShell.Run """" & exePath & """", 0, False
