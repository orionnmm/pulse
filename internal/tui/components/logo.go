package components

import (
	"embed"
	"strings"
)

//go:embed logos/*.txt
var logoFiles embed.FS

func SystemLogo(osName, distro string) string {
	osName = strings.ToLower(osName)
	distro = strings.ToLower(distro)

	filename := "logos/pulse.txt"

	switch {
	case strings.Contains(osName, "darwin"),
		strings.Contains(osName, "mac"):
		filename = "logos/macos.txt"

	case distro == "ubuntu":
		filename = "logos/ubuntu.txt"

	case distro == "debian":
		filename = "logos/debian.txt"

	case distro == "arch":
		filename = "logos/arch.txt"

	case distro == "fedora":
		filename = "logos/fedora.txt"

	case distro == "kali":
		filename = "logos/kali.txt"

	case strings.Contains(osName, "windows"):
		filename = "logos/windows.txt"

	case strings.Contains(osName, "linux"):
		filename = "logos/pulse.txt"
	}

	data, err := logoFiles.ReadFile(filename)
	if err != nil {
		data, err = logoFiles.ReadFile("logos/pulse.txt")
	}

	if err != nil {
		return "PULSE"
	}

	return strings.TrimSpace(string(data))
}
