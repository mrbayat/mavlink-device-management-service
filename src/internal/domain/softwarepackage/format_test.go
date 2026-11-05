package softwarepackage_test

import (
	"errors"
	"testing"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/softwarepackage"
)

func TestDetectFileFormat_ZIP(t *testing.T) {
	t.Parallel()
	cases := [][]byte{
		{0x50, 0x4b, 0x03, 0x04},
		{0x50, 0x4b, 0x05, 0x06},
		{0x50, 0x4b, 0x07, 0x08, 0x00},
	}
	for _, raw := range cases {
		got, err := softwarepackage.DetectFileFormat(raw)
		if err != nil || got != softwarepackage.FileFormatZIP {
			t.Fatalf("raw=%v got=%q err=%v", raw, got, err)
		}
	}
}

func TestDetectFileFormat_RejectsNonZIP(t *testing.T) {
	t.Parallel()
	cases := [][]byte{
		nil,
		{0x50, 0x4b},
		{0x50, 0x4b, 0x01, 0x02},
		[]byte("ELF"),
		{0x7f, 'E', 'L', 'F'},
	}
	for _, raw := range cases {
		_, err := softwarepackage.DetectFileFormat(raw)
		if !errors.Is(err, domain.ErrInvalidSoftwarePackageFormat) {
			t.Fatalf("raw=%v err=%v", raw, err)
		}
	}
}
