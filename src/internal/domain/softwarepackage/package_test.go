package softwarepackage_test

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/softwarepackage"
)

var testActor = uuid.MustParse("01900000-0000-7000-8000-0000000000aa")

func TestNew_ActivePackage(t *testing.T) {
	t.Parallel()
	binary := append([]byte{0x50, 0x4b, 0x03, 0x04}, []byte("agent-binary")...)
	sum := sha256.Sum256(binary)
	got, err := softwarepackage.New(
		"agent linux",
		"stable build",
		softwarepackage.SoftwareTypeDMLink,
		softwarepackage.OSTypeLinux,
		"1.0.0",
		hex.EncodeToString(sum[:]),
		binary,
		"agent-linux",
		"application/octet-stream",
		int64(len(binary)),
		false,
		testActor,
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID == uuid.Nil || got.ID.Version() != 7 {
		t.Fatalf("id version: %v", got.ID)
	}
	if got.Status != softwarepackage.StatusActive {
		t.Fatalf("status: %s", got.Status)
	}
	if got.Name != "agent linux" || got.Description != "stable build" {
		t.Fatalf("names: %+v", got)
	}
	if got.SoftwareType != softwarepackage.SoftwareTypeDMLink || got.OSType != softwarepackage.OSTypeLinux {
		t.Fatalf("type/os: %+v", got)
	}
	if got.FileFormat != softwarepackage.FileFormatZIP {
		t.Fatalf("file_format=%q", got.FileFormat)
	}
	if got.Version != "1.0.0" || got.FileSize != int64(len(binary)) {
		t.Fatalf("version/size: %+v", got)
	}
	if !got.CreatedAt.Equal(got.UpdatedAt) || got.CreatedAt.Location() != time.UTC {
		t.Fatalf("timestamps: created=%v updated=%v", got.CreatedAt, got.UpdatedAt)
	}
	if got.DeactivatedAt != nil || got.DeactivatedBy != nil {
		t.Fatal("active package must have empty deactivation fields")
	}
	if got.CreatedBy != testActor || got.UpdatedBy != testActor {
		t.Fatalf("actors: created=%s updated=%s", got.CreatedBy, got.UpdatedBy)
	}
	if got.CreatedBy == domain.LegacySystemActorID {
		t.Fatal("created_by must not be SystemActorID")
	}
}

func TestDeactivate_MarksInactive(t *testing.T) {
	t.Parallel()
	binary := []byte{0x50, 0x4b, 0x03, 0x04, 'x'}
	digest := sha256.Sum256(binary)
	got, err := softwarepackage.New(
		"pkg", "", softwarepackage.SoftwareTypeDMLink, softwarepackage.OSTypeLinux, "1.0.0",
		hex.EncodeToString(digest[:]), binary, "pkg.bin", "application/octet-stream", int64(len(binary)), false, testActor,
	)
	if err != nil {
		t.Fatal(err)
	}
	later := uuid.MustParse("01900000-0000-7000-8000-0000000000bb")
	if err := got.Deactivate(later); err != nil {
		t.Fatal(err)
	}
	if got.Status != softwarepackage.StatusInactive || got.DeactivatedAt == nil || got.DeactivatedBy == nil {
		t.Fatalf("deactivate: %+v", got)
	}
	if *got.DeactivatedBy != later || got.UpdatedBy != later {
		t.Fatalf("actors: %+v", got)
	}
	if err := got.Deactivate(later); err != domain.ErrAlreadyInactive {
		t.Fatalf("got %v", err)
	}
	if err := got.Activate(later); err != nil {
		t.Fatal(err)
	}
	if got.Status != softwarepackage.StatusActive || got.DeactivatedAt != nil || got.DeactivatedBy != nil {
		t.Fatalf("activate: %+v", got)
	}
	if err := got.Activate(later); err != domain.ErrAlreadyActive {
		t.Fatalf("got %v", err)
	}
}

func TestNew_RejectsNilActor(t *testing.T) {
	t.Parallel()
	binary := []byte{0x50, 0x4b, 0x03, 0x04, 'x'}
	sum := sha256.Sum256(binary)
	_, err := softwarepackage.New(
		"pkg", "", softwarepackage.SoftwareTypeDMLink, softwarepackage.OSTypeLinux, "1.0.0",
		hex.EncodeToString(sum[:]), binary, "pkg.bin", "application/octet-stream", int64(len(binary)), false, uuid.Nil,
	)
	if err != domain.ErrInvalidCreatedBy || !domain.IsValidation(err) {
		t.Fatalf("got %v", err)
	}
}

func TestNew_TrimsFields(t *testing.T) {
	t.Parallel()
	binary := []byte{0x50, 0x4b, 0x03, 0x04, 'x'}
	sum := sha256.Sum256(binary)
	got, err := softwarepackage.New(
		" agent ", " note ", softwarepackage.SoftwareTypeGCSConnector, softwarepackage.OSTypeWindows, " 2.0.0 ",
		hex.EncodeToString(sum[:]), binary, " gcs.exe ", " application/octet-stream ", int64(len(binary)), false, testActor,
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "agent" || got.Description != "note" || got.Version != "2.0.0" {
		t.Fatalf("trim meta: %+v", got)
	}
	if got.OriginalFilename != "gcs.exe" || got.ContentType != "application/octet-stream" {
		t.Fatalf("trim file: %+v", got)
	}
}

func TestNew_InvalidInputs(t *testing.T) {
	t.Parallel()
	binary := []byte{0x50, 0x4b, 0x03, 0x04, 'x'}
	digest := sha256.Sum256(binary)
	sum := hex.EncodeToString(digest[:])
	cases := []struct {
		name string
		fn   func() error
		want error
	}{
		{
			name: "empty name",
			fn: func() error {
				_, err := softwarepackage.New("", "", softwarepackage.SoftwareTypeDMLink, softwarepackage.OSTypeLinux, "1", sum, binary, "a.bin", "application/octet-stream", int64(len(binary)), false, testActor)
				return err
			},
			want: domain.ErrInvalidSoftwarePackageName,
		},
		{
			name: "bad type",
			fn: func() error {
				_, err := softwarepackage.New("n", "", softwarepackage.SoftwareType("OTHER"), softwarepackage.OSTypeLinux, "1", sum, binary, "a.bin", "application/octet-stream", int64(len(binary)), false, testActor)
				return err
			},
			want: domain.ErrInvalidSoftwareType,
		},
		{
			name: "bad os",
			fn: func() error {
				_, err := softwarepackage.New("n", "", softwarepackage.SoftwareTypeDMLink, softwarepackage.OSType("MACOS"), "1", sum, binary, "a.bin", "application/octet-stream", int64(len(binary)), false, testActor)
				return err
			},
			want: domain.ErrInvalidOSType,
		},
		{
			name: "empty version",
			fn: func() error {
				_, err := softwarepackage.New("n", "", softwarepackage.SoftwareTypeDMLink, softwarepackage.OSTypeLinux, "", sum, binary, "a.bin", "application/octet-stream", int64(len(binary)), false, testActor)
				return err
			},
			want: domain.ErrInvalidSoftwarePackageVersion,
		},
		{
			name: "bad checksum",
			fn: func() error {
				_, err := softwarepackage.New("n", "", softwarepackage.SoftwareTypeDMLink, softwarepackage.OSTypeLinux, "1", "zz", binary, "a.bin", "application/octet-stream", int64(len(binary)), false, testActor)
				return err
			},
			want: domain.ErrInvalidSoftwarePackageChecksum,
		},
		{
			name: "size mismatch",
			fn: func() error {
				_, err := softwarepackage.New("n", "", softwarepackage.SoftwareTypeDMLink, softwarepackage.OSTypeLinux, "1", sum, binary, "a.bin", "application/octet-stream", 2, false, testActor)
				return err
			},
			want: domain.ErrInvalidSoftwarePackageBinary,
		},
		{
			name: "control in name",
			fn: func() error {
				_, err := softwarepackage.New("a\nb", "", softwarepackage.SoftwareTypeDMLink, softwarepackage.OSTypeLinux, "1", sum, binary, "a.bin", "application/octet-stream", int64(len(binary)), false, testActor)
				return err
			},
			want: domain.ErrInvalidSoftwarePackageName,
		},
		{
			name: "long description",
			fn: func() error {
				_, err := softwarepackage.New("n", strings.Repeat("x", 513), softwarepackage.SoftwareTypeDMLink, softwarepackage.OSTypeLinux, "1", sum, binary, "a.bin", "application/octet-stream", int64(len(binary)), false, testActor)
				return err
			},
			want: domain.ErrInvalidSoftwarePackageDescription,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.fn()
			if err != tc.want || !domain.IsValidation(err) {
				t.Fatalf("got %v want %v", err, tc.want)
			}
		})
	}
}

func TestNew_RejectsNonZIP(t *testing.T) {
	t.Parallel()
	binary := []byte("not-a-zip")
	sum := sha256.Sum256(binary)
	_, err := softwarepackage.New(
		"pkg", "", softwarepackage.SoftwareTypeDMLink, softwarepackage.OSTypeLinux, "1.0.0",
		hex.EncodeToString(sum[:]), binary, "a.bin", "application/octet-stream", int64(len(binary)), false, testActor,
	)
	if err != domain.ErrInvalidSoftwarePackageFormat || !domain.IsValidation(err) {
		t.Fatalf("got %v", err)
	}
}
