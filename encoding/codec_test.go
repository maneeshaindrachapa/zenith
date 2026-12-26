package encoding

import (
	"errors"
	"fmt"
	"reflect"
	"sort"
	"sync"
	"testing"
)

type testCodec struct{}

func (testCodec) Encode(map[string]any) ([]byte, error) {
	return []byte("ok"), nil
}

func (testCodec) Decode([]byte, *map[string]any) error {
	return nil
}

func TestCodecForRegisteredFormats(t *testing.T) {
	for _, format := range []string{"json", ".json", " JSON ", "dotenv", "env"} {
		codec, err := CodecFor(format)
		if err != nil {
			t.Fatalf("CodecFor(%q) returned error: %v", format, err)
		}
		if codec == nil {
			t.Fatalf("CodecFor(%q) returned nil codec", format)
		}
	}
}

func TestEncoderForAndDecoderFor(t *testing.T) {
	if _, err := EncoderFor("json"); err != nil {
		t.Fatalf("EncoderFor() returned error: %v", err)
	}
	if _, err := DecoderFor("json"); err != nil {
		t.Fatalf("DecoderFor() returned error: %v", err)
	}
}

func TestRegister(t *testing.T) {
	codec := testCodec{}
	if err := Register(" custom-test ", codec); err != nil {
		t.Fatalf("Register() returned error: %v", err)
	}
	t.Cleanup(func() {
		codecsMu.Lock()
		delete(codecs, "custom-test")
		codecsMu.Unlock()
	})

	got, err := CodecFor("custom-test")
	if err != nil {
		t.Fatalf("CodecFor() returned error: %v", err)
	}
	if got != codec {
		t.Fatalf("CodecFor() = %#v, want %#v", got, codec)
	}
}

func TestRegisterErrors(t *testing.T) {
	if err := Register("", testCodec{}); err == nil {
		t.Fatal("Register() with empty format returned nil error")
	} else if !errors.Is(err, ErrRegistry) {
		t.Fatalf("Register() error = %v, want ErrRegistry", err)
	}

	if err := Register("bad", nil); err == nil {
		t.Fatal("Register() with nil codec returned nil error")
	} else if !errors.Is(err, ErrRegistry) {
		t.Fatalf("Register() error = %v, want ErrRegistry", err)
	}
}

func TestCodecForUnknownFormat(t *testing.T) {
	_, err := CodecFor("xml")
	if err == nil {
		t.Fatal("CodecFor() with unknown format returned nil error")
	}
	if !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("CodecFor() error = %v, want ErrUnsupportedFormat", err)
	}
	var formatErr *ConfigError
	if !errors.As(err, &formatErr) {
		t.Fatalf("CodecFor() error = %v, want ConfigError", err)
	}
	if formatErr.Format != "xml" {
		t.Fatalf("ConfigError.Format = %q, want %q", formatErr.Format, "xml")
	}
}

func TestRegisteredFormats(t *testing.T) {
	want := []string{"dotenv", "env", "json", "toml", "yaml", "yml"}
	if got := RegisteredFormats(); !reflect.DeepEqual(got, want) {
		t.Fatalf("RegisteredFormats() = %#v, want %#v", got, want)
	}
}

func TestRegistryConcurrentAccess(t *testing.T) {
	const format = "concurrent-test"
	codec := testCodec{}
	if err := Register(format, codec); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		codecsMu.Lock()
		delete(codecs, format)
		codecsMu.Unlock()
	})

	start := make(chan struct{})
	var workers sync.WaitGroup
	for range 4 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			for range 100 {
				if err := Register(format, codec); err != nil {
					t.Errorf("Register() returned error: %v", err)
					return
				}
				if got, err := CodecFor(format); err != nil || got != codec {
					t.Errorf("CodecFor() = %#v, %v; want %#v, nil", got, err, codec)
					return
				}
				if got, err := EncoderFor(format); err != nil || got != codec {
					t.Errorf("EncoderFor() = %#v, %v; want %#v, nil", got, err, codec)
					return
				}
				if got, err := DecoderFor(format); err != nil || got != codec {
					t.Errorf("DecoderFor() = %#v, %v; want %#v, nil", got, err, codec)
					return
				}
				formats := RegisteredFormats()
				if !sort.StringsAreSorted(formats) {
					t.Errorf("RegisteredFormats() returned unsorted formats: %v", formats)
					return
				}
				index := sort.SearchStrings(formats, format)
				if index == len(formats) || formats[index] != format {
					t.Errorf("RegisteredFormats() = %v, missing %q", formats, format)
					return
				}
			}
		}()
	}
	close(start)
	workers.Wait()
}

func TestRegistryConcurrentEnumeration(t *testing.T) {
	const writerCount, registrations = 4, 25
	names := make([][]string, writerCount)
	want := RegisteredFormats()
	for writer := range names {
		for i := range registrations {
			format := fmt.Sprintf("concurrent-enumeration-%d-%d", writer, i)
			names[writer] = append(names[writer], format)
			want = append(want, format)
		}
	}
	sort.Strings(want)
	t.Cleanup(func() {
		codecsMu.Lock()
		defer codecsMu.Unlock()
		for _, formats := range names {
			for _, format := range formats {
				delete(codecs, format)
			}
		}
	})

	start := make(chan struct{})
	var workers sync.WaitGroup
	for _, formats := range names {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			for _, format := range formats {
				if err := Register(format, testCodec{}); err != nil {
					t.Errorf("Register(%q): %v", format, err)
					return
				}
			}
		}()
	}
	workers.Add(1)
	go func() {
		defer workers.Done()
		<-start
		for range 100 {
			snapshot := RegisteredFormats()
			if !sort.StringsAreSorted(snapshot) {
				t.Errorf("RegisteredFormats() returned unsorted formats: %v", snapshot)
				return
			}
			for _, format := range snapshot {
				if codec, err := CodecFor(format); err != nil || codec == nil {
					t.Errorf("snapshot format %q has no codec: %v", format, err)
					return
				}
			}
		}
	}()
	close(start)
	workers.Wait()

	got := RegisteredFormats()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("RegisteredFormats() = %v, want %v", got, want)
	}
	got[0] = "modified-snapshot"
	if snapshot := RegisteredFormats(); !reflect.DeepEqual(snapshot, want) {
		t.Fatalf("modifying a snapshot changed registry formats: %v", snapshot)
	}
}
