package config

import (
	"log/slog"
	"reflect"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr bool
	}{
		{name: "defaults", want: Config{Addr: ":8080", LogLevel: slog.LevelInfo}},
		{
			name: "overrides",
			env:  map[string]string{"APP_ADDR": ":9000", "APP_LOG_LEVEL": "debug"},
			want: Config{Addr: ":9000", LogLevel: slog.LevelDebug},
		},
		{
			name: "origins",
			env:  map[string]string{"APP_CORS_ORIGINS": " https://a.example , https://b.example,"},
			want: Config{Addr: ":8080", LogLevel: slog.LevelInfo, CORSOrigins: []string{"https://a.example", "https://b.example"}},
		},
		{name: "bad level", env: map[string]string{"APP_LOG_LEVEL": "loud"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := Load(func(k string) string { return tt.env[k] })
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
