MAVLink device GCS connector - connection package (Windows)

Copy this whole folder to the ground station, then double-click:

    install.cmd

Accept the Administrator prompt. A menu lets you install MAVLink and video,
MAVLink only or video only, show status and logs, restart, stop, or remove
everything.

Unattended (elevated PowerShell):  .\install.cmd -Install all -Yes

Mission Planner: connect with TCP to 127.0.0.1 port 5760. For video set the
HUD pipeline once; see MISSION-PLANNER-VIDEO.md in
C:\Program Files\mavlink-device-gcs-connector after installing.
