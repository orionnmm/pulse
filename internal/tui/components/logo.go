package components

import (
	"embed"
	"strings"
)

//go:embed logos/*.txt
var logoFiles embed.FS

func SystemLogo(osName, distro string) string {
	osName = strings.ToLower(strings.TrimSpace(osName))
	distro = strings.ToLower(strings.TrimSpace(distro))

	filename := "logos/pulse.txt"

	switch {
	case strings.Contains(osName, "darwin"),
		strings.Contains(osName, "mac"):
		filename = "logos/macos.txt"

	case strings.Contains(distro, "cachy"):
		filename = "logos/cachyos.txt"

	case strings.Contains(distro, "rocky"):
		filename = "logos/rocky.txt"

	case strings.Contains(distro, "red hat"),
		strings.Contains(distro, "redhat"),
		strings.Contains(distro, "rhel"),
		strings.Contains(distro, "enterprise linux"):
		filename = "logos/redhat.txt"

	case strings.Contains(distro, "alma"):
		filename = "logos/almalinux.txt"

	case strings.Contains(distro, "opensuse"),
		strings.Contains(distro, "open suse"),
		strings.Contains(distro, "sles"),
		strings.Contains(distro, "suse"):
		filename = "logos/opensuse.txt"

	case strings.Contains(distro, "linuxmint"),
		strings.Contains(distro, "linux mint"),
		strings.Contains(distro, "mint"):
		filename = "logos/linuxmint.txt"

	case distro == "pop" || strings.Contains(distro, "pop!") || strings.Contains(distro, "pop os") || strings.Contains(distro, "pop_os"):
		filename = "logos/popos.txt"

	case strings.Contains(distro, "manjaro"):
		filename = "logos/manjaro.txt"

	case strings.Contains(distro, "nixos") || strings.Contains(distro, "nix os"):
		filename = "logos/nixos.txt"

	case strings.Contains(distro, "alpine"):
		filename = "logos/alpine.txt"

	case strings.Contains(distro, "centos"):
		filename = "logos/centos.txt"

	case strings.Contains(distro, "ubuntu"):
		filename = "logos/ubuntu.txt"

	case strings.Contains(distro, "debian"):
		filename = "logos/debian.txt"

	case strings.Contains(distro, "arch"):
		filename = "logos/arch.txt"

	case strings.Contains(distro, "fedora"):
		filename = "logos/fedora.txt"

	case strings.Contains(distro, "kali"):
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
