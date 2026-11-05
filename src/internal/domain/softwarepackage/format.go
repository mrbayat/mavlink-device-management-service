package softwarepackage

import "mavlink-device-management-service/internal/domain"

// FileFormat is the detected binary container format. Only zip is accepted.
type FileFormat string

const FileFormatZIP FileFormat = "zip"

// DetectFileFormat inspects magic bytes. Only ZIP local/EOCD/spanned signatures are accepted.
func DetectFileFormat(data []byte) (FileFormat, error) {
	if isZIP(data) {
		return FileFormatZIP, nil
	}
	return "", domain.ErrInvalidSoftwarePackageFormat
}

func isZIP(data []byte) bool {
	if len(data) < 4 {
		return false
	}
	if data[0] != 'P' || data[1] != 'K' {
		return false
	}
	switch {
	case data[2] == 0x03 && data[3] == 0x04: // local file header
		return true
	case data[2] == 0x05 && data[3] == 0x06: // empty archive (EOCD)
		return true
	case data[2] == 0x07 && data[3] == 0x08: // spanned archive
		return true
	default:
		return false
	}
}
