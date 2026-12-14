package connection

import _ "embed"

// The package carries only small launchers. The real installers ship inside
// the uploaded software zips (installer/install.sh, installer/install.ps1),
// so they are versioned and tested with the programs they install and a fix
// does not need a Management release.

//go:embed assets/dm_link/install.sh
var dmLinkInstallScript []byte

//go:embed assets/dm_link/README.txt
var dmLinkReadme []byte

//go:embed assets/gcs_controller/install.ps1
var gcsInstallScript []byte

//go:embed assets/gcs_controller/install.cmd
var gcsInstallLauncher []byte

//go:embed assets/gcs_controller/README.txt
var gcsReadme []byte
