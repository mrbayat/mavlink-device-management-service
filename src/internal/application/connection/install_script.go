package connection

import _ "embed"

//go:embed assets/dm_link/install.sh
var dmLinkInstallScript []byte

//go:embed assets/gcs_controller/install.ps1
var gcsInstallScript []byte

//go:embed assets/gcs_controller/uninstall.ps1
var gcsUninstallScript []byte
