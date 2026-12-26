package zenith

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type benchmarkConfig struct {
	Name     string            `json:"name"`
	Port     int               `json:"port"`
	Enabled  bool              `json:"enabled"`
	Hosts    []string          `json:"hosts"`
	Database benchmarkDatabase `json:"database"`
}

type benchmarkDatabase struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

type benchmarkInput struct {
	format string
	data   []byte
	want   benchmarkConfig
}

func benchmarkFlatInputs() []benchmarkInput {
	want := benchmarkConfig{Name: "Zenith", Port: 8080, Enabled: true}
	return []benchmarkInput{
		{format: "json", data: []byte(`{"name":"Zenith","port":8080,"enabled":true}`), want: want},
		{format: "yaml", data: []byte("name: Zenith\nport: 8080\nenabled: true\n"), want: want},
		{format: "toml", data: []byte("name = \"Zenith\"\nport = 8080\nenabled = true\n"), want: want},
		{format: "env", data: []byte("NAME=Zenith\nPORT=8080\nENABLED=true\n"), want: want},
	}
}

func benchmarkNestedInputs() []benchmarkInput {
	hosts := make([]string, 64)
	for i := range hosts {
		hosts[i] = "host.local"
	}
	hostList := strings.TrimSuffix(strings.Repeat(`"host.local",`, len(hosts)), ",")
	want := benchmarkConfig{
		Name:     "Zenith",
		Port:     8080,
		Enabled:  true,
		Hosts:    hosts,
		Database: benchmarkDatabase{Host: "db.local", Port: 5432},
	}
	return []benchmarkInput{
		{format: "json", data: []byte(fmt.Sprintf(`{"name":"Zenith","port":8080,"enabled":true,"hosts":[%s],"database":{"host":"db.local","port":5432}}`, hostList)), want: want},
		{format: "yaml", data: []byte(fmt.Sprintf("name: Zenith\nport: 8080\nenabled: true\nhosts: [%s]\ndatabase:\n  host: db.local\n  port: 5432\n", hostList)), want: want},
		{format: "toml", data: []byte(fmt.Sprintf("name = \"Zenith\"\nport = 8080\nenabled = true\nhosts = [%s]\n[database]\nhost = \"db.local\"\nport = 5432\n", hostList)), want: want},
	}
}

func BenchmarkDecode(b *testing.B) {
	for _, group := range []struct {
		name   string
		inputs []benchmarkInput
	}{
		{name: "flat", inputs: benchmarkFlatInputs()},
		{name: "nested", inputs: benchmarkNestedInputs()},
	} {
		for _, input := range group.inputs {
			b.Run(group.name+"/"+input.format, func(b *testing.B) {
				var got benchmarkConfig
				if err := Decode(input.data, input.format, &got); err != nil {
					b.Fatal(err)
				}
				if !reflect.DeepEqual(got, input.want) {
					b.Fatalf("Decode() = %#v, want %#v", got, input.want)
				}

				b.ReportAllocs()
				b.SetBytes(int64(len(input.data)))
				for b.Loop() {
					var cfg benchmarkConfig
					if err := Decode(input.data, input.format, &cfg); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

func BenchmarkLoad(b *testing.B) {
	for _, input := range benchmarkFlatInputs() {
		b.Run(input.format, func(b *testing.B) {
			path := filepath.Join(b.TempDir(), "config."+input.format)
			if err := os.WriteFile(path, input.data, 0o600); err != nil {
				b.Fatal(err)
			}
			var got benchmarkConfig
			if err := Load(path, &got); err != nil {
				b.Fatal(err)
			}
			if !reflect.DeepEqual(got, input.want) {
				b.Fatalf("Load() = %#v, want %#v", got, input.want)
			}

			b.ReportAllocs()
			b.SetBytes(int64(len(input.data)))
			for b.Loop() {
				var cfg benchmarkConfig
				if err := Load(path, &cfg); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
