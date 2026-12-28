package storage

import (
	"strings"
	"testing"
	"time"
)

func TestBuildObjectKeyHierarchy(t *testing.T) {
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)

	k1, f1, err := BuildObjectKey(FolderAvatars, nil, "png", now)
	if err != nil {
		t.Fatal(err)
	}
	if f1 != "studio/avatars" || !strings.HasPrefix(k1, "studio/avatars/20261222-") || !strings.HasSuffix(k1, ".png") {
		t.Fatalf("unexpected studio key: folder=%q key=%q", f1, k1)
	}

	pid := int64(42)
	k2, f2, err := BuildObjectKey(FolderBriefs, &pid, "pdf", now)
	if err != nil {
		t.Fatal(err)
	}
	if f2 != "projects/42/briefs" || !strings.HasPrefix(k2, "projects/42/briefs/20261222-") || !strings.HasSuffix(k2, ".pdf") {
		t.Fatalf("unexpected project key: folder=%q key=%q", f2, k2)
	}
}

func TestValidateMediaGuards(t *testing.T) {
	pngHeader := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00}
	ct, ext, err := ValidateMedia("avatar", "foto.png", pngHeader)
	if err != nil || ct != "image/png" || ext != "png" {
		t.Fatalf("expected valid png, got ct=%q ext=%q err=%v", ct, ext, err)
	}

	// Avatar tidak boleh PDF
	if _, _, err := ValidateMedia("avatar", "doc.pdf", []byte("%PDF-1.4\n...")); err != ErrUnsupportedType {
		t.Fatalf("expected ErrUnsupportedType for PDF avatar, got %v", err)
	}

	// Brief boleh PDF
	ctPDF, extPDF, err := ValidateMedia("brief", "brief.pdf", []byte("%PDF-1.4\n..."))
	if err != nil || ctPDF != "application/pdf" || extPDF != "pdf" {
		t.Fatalf("expected valid pdf brief, got ct=%q ext=%q err=%v", ctPDF, extPDF, err)
	}
}
