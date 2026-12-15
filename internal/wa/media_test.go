package wa

import (
	"testing"

	"go.mau.fi/whatsmeow"
)

func TestStoredMediaTellsWhatsmeowItsType(t *testing.T) {
	d := &mediaDownloadable{mediaType: whatsmeow.MediaImage}
	if got := whatsmeow.GetMediaType(d); got != whatsmeow.MediaImage {
		t.Fatalf("want %q, got %q: whatsmeow would refuse the download", whatsmeow.MediaImage, got)
	}
}
