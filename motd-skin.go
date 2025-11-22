package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

const version = "1.1.0"

type Config struct {
	HeaderColor       string   `json:"header_color"`
	LabelColor        string   `json:"label_color"`
	ValueColor        string   `json:"value_color"`
	BorderColor       string   `json:"border_color"`
	ResetColor        string   `json:"reset_color"`
	BorderTopLeft     string   `json:"border_top_left"`
	BorderTopRight    string   `json:"border_top_right"`
	BorderBottomLeft  string   `json:"border_bottom_left"`
	BorderBottomRight string   `json:"border_bottom_right"`
	BorderHorizontal  string   `json:"border_horizontal"`
	BorderVertical    string   `json:"border_vertical"`
	ShowVMware        bool     `json:"show_vmware"`
	ShowProxmox       bool     `json:"show_proxmox"`
	ShowNetwork       bool     `json:"show_network"`
	ShowDNS           bool     `json:"show_dns"`
	ShowHostname      bool     `json:"show_hostname"`
	ShowUptime        bool     `json:"show_uptime"`
	ShowKernel        bool     `json:"show_kernel"`
	Banner            []string `json:"banner"`
	Width             int      `json:"width"`
}

func defaultConfig() *Config {
	return &Config{
		HeaderColor:       "\033[1;36m", // Cyan bold
		LabelColor:        "\033[1;33m", // Yellow bold
		ValueColor:        "\033[0;37m", // White
		BorderColor:       "\033[1;34m", // Blue bold
		ResetColor:        "\033[0m",
		BorderTopLeft:     "╔",
		BorderTopRight:    "╗",
		BorderBottomLeft:  "╚",
		BorderBottomRight: "╝",
		BorderHorizontal:  "═",
		BorderVertical:    "║",
		ShowVMware:        true,
		ShowProxmox:       true,
		ShowNetwork:       true,
		ShowDNS:           true,
		ShowHostname:      true,
		ShowUptime:        true,
		ShowKernel:        true,
		Banner:            []string{},
		Width:             60,
	}
}

var skins = map[string]*Config{
	"default": defaultConfig(),
	"minimal": {
		HeaderColor:       "\033[1;37m",
		LabelColor:        "\033[0;37m",
		ValueColor:        "\033[0;37m",
		BorderColor:       "\033[0;37m",
		ResetColor:        "\033[0m",
		BorderTopLeft:     "+",
		BorderTopRight:    "+",
		BorderBottomLeft:  "+",
		BorderBottomRight: "+",
		BorderHorizontal:  "-",
		BorderVertical:    "|",
		ShowVMware:        true,
		ShowProxmox:       true,
		ShowNetwork:       true,
		ShowDNS:           true,
		ShowHostname:      true,
		ShowUptime:        true,
		ShowKernel:        true,
		Width:             60,
	},
	"hacker": {
		HeaderColor:       "\033[1;32m",
		LabelColor:        "\033[0;32m",
		ValueColor:        "\033[1;32m",
		BorderColor:       "\033[0;32m",
		ResetColor:        "\033[0m",
		BorderTopLeft:     "┌",
		BorderTopRight:    "┐",
		BorderBottomLeft:  "└",
		BorderBottomRight: "┘",
		BorderHorizontal:  "─",
		BorderVertical:    "│",
		ShowVMware:        true,
		ShowProxmox:       true,
		ShowNetwork:       true,
		ShowDNS:           true,
		ShowHostname:      true,
		ShowUptime:        true,
		ShowKernel:        true,
		Width:             60,
	},
	"colorful": {
		HeaderColor:       "\033[1;35m",
		LabelColor:        "\033[1;33m",
		ValueColor:        "\033[1;36m",
		BorderColor:       "\033[1;31m",
		ResetColor:        "\033[0m",
		BorderTopLeft:     "╔",
		BorderTopRight:    "╗",
		BorderBottomLeft:  "╚",
		BorderBottomRight: "╝",
		BorderHorizontal:  "═",
		BorderVertical:    "║",
		ShowVMware:        true,
		ShowProxmox:       true,
		ShowNetwork:       true,
		ShowDNS:           true,
		ShowHostname:      true,
		ShowUptime:        true,
		ShowKernel:        true,
		Width:             60,
	},
}

func main() {
	skinName := flag.String("skin", "default", "Skin name: default, minimal, hacker, colorful")
	configFile := flag.String("config", "", "Path to custom JSON config file")
	generateConfig := flag.Bool("generate-config", false, "Generate sample config file")
	listSkins := flag.Bool("list-skins", false, "List available skins")
	width := flag.Int("width", 0, "Override display width")
	install := flag.Bool("install", false, "Install as MOTD and add cron job (requires root)")
	CMDversion := flag.Bool("version", false, "Get version")
	flag.Parse()

	if *CMDversion {
		fmt.Println("motd-skin version", version)
		return
	}

	if *install {
		if err := installSplash(*skinName, *configFile); err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Installation failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Splash installed successfully!")
		fmt.Println("- MOTD file: /etc/motd, /run/motd.dynamic")
		fmt.Println("- Cron job: every 20 minutes")
		fmt.Println("- -- You should restart the OpenSSH daemon to apply the changes --")
		return
	}

	if *listSkins {
		fmt.Println("Available skins:")
		for name := range skins {
			fmt.Printf("  - %s\n", name)
		}
		return
	}

	if *generateConfig {
		cfg := defaultConfig()
		cfg.Banner = []string{
			"  ____  _____ ______     _______ ____  ",
			" / ___|| ____|  _ \\ \\   / / ____|  _ \\ ",
			" \\___ \\|  _| | |_) \\ \\ / /|  _| | |_) |",
			"  ___) | |___|  _ < \\ V / | |___|  _ < ",
			" |____/|_____|_| \\_\\ \\_/  |_____|_| \\_\\",
		}
		data, _ := json.MarshalIndent(cfg, "", "  ")
		fmt.Println(string(data))
		return
	}
	var cfg *Config
	if *configFile != "" {
		cfg = loadConfig(*configFile)
	} else if skin, ok := skins[*skinName]; ok {
		cfg = skin
	} else {
		cfg = defaultConfig()
	}

	if *width > 0 {
		cfg.Width = *width
	}
	displaySplash(cfg)
}

func loadConfig(path string) *Config {
	cfg := defaultConfig()
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg
	}
	_ = json.Unmarshal(data, cfg)
	return cfg
}

func displaySplash(cfg *Config) {
	w := cfg.Width

	fmt.Printf("%s%s%s%s%s\n",
		cfg.BorderColor, cfg.BorderTopLeft,
		strings.Repeat(cfg.BorderHorizontal, w-2),
		cfg.BorderTopRight, cfg.ResetColor)

	if len(cfg.Banner) > 0 {
		for _, line := range cfg.Banner {
			printLine(cfg, line, true)
		}
		printSeparator(cfg)
	}
	if cfg.ShowHostname {
		hostname, _ := os.Hostname()
		printField(cfg, "Hostname", hostname)
	}
	if cfg.ShowKernel {
		kernel := runCmd("uname", "-r")
		printField(cfg, "Kernel", kernel)
	}
	if cfg.ShowUptime {
		uptime := getUptime()
		printField(cfg, "Uptime", uptime)
	}
	if cfg.ShowNetwork {
		printSeparator(cfg)
		printHeader(cfg, "Network")
		interfaces := getNetworkInterfaces()
		for _, iface := range interfaces {
			printField(cfg, iface.Name, iface.IP)
		}
	}
	if cfg.ShowDNS {
		printSeparator(cfg)
		printHeader(cfg, "DNS")
		dns := getDNSServers()
		for i, server := range dns {
			printField(cfg, fmt.Sprintf("DNS %d", i+1), server)
		}
	}

	// VMware information
	if cfg.ShowVMware {
		vmInfo := getVMwareInfo()
		if len(vmInfo) > 0 {
			printSeparator(cfg)
			printHeader(cfg, "VMware")
			for k, v := range vmInfo {
				printField(cfg, k, v)
			}
		}
	}
	// Proxmox information
	if cfg.ShowProxmox {
		pveInfo := getProxmoxInfo()
		if len(pveInfo) > 0 {
			printSeparator(cfg)
			printHeader(cfg, "Proxmox")
			for k, v := range pveInfo {
				printField(cfg, k, v)
			}
		}
	}
	fmt.Printf("%s%s%s%s%s\n",
		cfg.BorderColor, cfg.BorderBottomLeft,
		strings.Repeat(cfg.BorderHorizontal, w-2),
		cfg.BorderBottomRight, cfg.ResetColor)
}

func printLine(cfg *Config, text string, center bool) {
	w := cfg.Width - 4
	if len(text) > w {
		text = text[:w]
	}

	var content string
	if center {
		padding := (w - len(text)) / 2
		content = strings.Repeat(" ", padding) + text + strings.Repeat(" ", w-len(text)-padding)
	} else {
		content = text + strings.Repeat(" ", w-len(text))
	}

	fmt.Printf("%s%s%s %s%s %s%s%s\n",
		cfg.BorderColor, cfg.BorderVertical,
		cfg.HeaderColor, content,
		cfg.BorderColor, cfg.BorderVertical, cfg.ResetColor, "")
}

func printHeader(cfg *Config, text string) {
	printLine(cfg, text, true)
}

func printField(cfg *Config, label, value string) {
	w := cfg.Width - 4
	labelWidth := 15
	valueWidth := w - labelWidth - 3
	if utf8.RuneCountInString(label) > labelWidth {
		runes := []rune(label)
		label = string(runes[:labelWidth-3]) + "..."
	}
	if utf8.RuneCountInString(value) > valueWidth {
		runes := []rune(value)
		value = string(runes[:valueWidth-3]) + "..."
	}
	labelRunes := utf8.RuneCountInString(label)
	valueRunes := utf8.RuneCountInString(value)
	labelPadding := labelWidth - labelRunes
	valuePadding := valueWidth - valueRunes

	fmt.Printf("%s%s%s %s%s%s : %s%s%s %s%s\n",
		cfg.BorderColor, cfg.BorderVertical,
		cfg.LabelColor, label, strings.Repeat(" ", labelPadding),
		cfg.ResetColor,
		cfg.ValueColor, value, strings.Repeat(" ", valuePadding),
		cfg.BorderColor, cfg.BorderVertical)
}

func printSeparator(cfg *Config) {
	w := cfg.Width - 2
	fmt.Printf("%s%s%s%s%s\n",
		cfg.BorderColor, cfg.BorderVertical,
		strings.Repeat(cfg.BorderHorizontal, w),
		cfg.BorderVertical, cfg.ResetColor)
}

func runCmd(name string, args ...string) string {
	cmd := exec.Command(name, args...)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	result := strings.TrimSpace(string(out))
	if idx := strings.Index(result, "\n"); idx != -1 {
		result = result[:idx]
	}
	return result
}

func getUptime() string {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return ""
	}
	var secs float64
	_, _ = fmt.Sscanf(string(data), "%f", &secs)

	days := int(secs) / 86400
	hours := (int(secs) % 86400) / 3600
	mins := (int(secs) % 3600) / 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, mins)
	}
	return fmt.Sprintf("%dh %dm", hours, mins)
}

type NetInterface struct {
	Name string
	IP   string
}

func getNetworkInterfaces() []NetInterface {
	var result []NetInterface

	ifaces, err := net.Interfaces()
	if err != nil {
		return result
	}

	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		if iface.Flags&net.FlagUp == 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok {
				if ipnet.IP.To4() != nil {
					result = append(result, NetInterface{
						Name: iface.Name,
						IP:   ipnet.IP.String(),
					})
				}
			}
		}
	}

	return result
}

func getDNSServers() []string {
	var servers []string

	file, err := os.Open("/etc/resolv.conf")
	if err != nil {
		return servers
	}
	defer func(file *os.File) {
		_ = file.Close()
	}(file)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "nameserver") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				servers = append(servers, fields[1])
			}
		}
	}

	return servers
}

func getVMwareInfo() map[string]string {
	info := make(map[string]string)
	toobox := FindProgram("vmware-toolbox-cmd")
	dmi, _ := os.ReadFile("/sys/class/dmi/id/sys_vendor")
	if !strings.Contains(strings.ToLower(string(dmi)), "vmware") {
		product, _ := os.ReadFile("/sys/class/dmi/id/product_name")
		if !strings.Contains(strings.ToLower(string(product)), "vmware") {
			return info
		}
	}

	if version := runCmd(toobox, "-v"); version != "" {
		info["Tools Version"] = version
	}

	sessionRaw := runCmdMultiline(toobox, "stat", "raw", "text", "session")
	for _, line := range strings.Split(sessionRaw, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "version = ") {
			info["ESXi Version"] = strings.TrimPrefix(line, "version = ")
		}
		if strings.HasPrefix(line, "uuid.bios = ") {
			uuid := strings.TrimPrefix(line, "uuid.bios = ")
			uuid = strings.ReplaceAll(uuid, " ", "")
			uuid = strings.ReplaceAll(uuid, "-", "")
			if len(uuid) == 32 {
				uuid = fmt.Sprintf("%s-%s-%s-%s-%s", uuid[0:8], uuid[8:12], uuid[12:16], uuid[16:20], uuid[20:32])
			}
			info["VM UUID"] = uuid
		}
	}

	hostRaw := runCmdMultiline(toobox, "stat", "raw", "text", "host")
	for _, line := range strings.Split(hostRaw, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "host.cpu.coresPerPkg = ") {
			info["Host Cores/Pkg"] = strings.TrimPrefix(line, "host.cpu.coresPerPkg = ")
		}
	}

	if mem := runCmd("vmware-toolbox-cmd", "stat", "memlimit"); mem != "" {
		info["Memory Limit"] = mem
	}
	if speed := runCmd("vmware-toolbox-cmd", "stat", "speed"); speed != "" {
		info["CPU Speed"] = speed + " MHz"
	}
	if session := runCmd("vmware-toolbox-cmd", "stat", "sessionid"); session != "" {
		info["Session ID"] = session
	}

	return info
}

func runCmdMultiline(name string, args ...string) string {
	cmd := exec.Command(name, args...)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func getProxmoxInfo() map[string]string {
	info := make(map[string]string)

	dmi, _ := os.ReadFile("/sys/class/dmi/id/sys_vendor")
	product, _ := os.ReadFile("/sys/class/dmi/id/product_name")

	isQemu := strings.Contains(strings.ToLower(string(dmi)), "qemu") ||
		strings.Contains(strings.ToLower(string(product)), "qemu") ||
		strings.Contains(strings.ToLower(string(product)), "proxmox")

	// Only continue if running on QEMU/Proxmox
	if !isQemu {
		// Check for Proxmox host or qemu-guest-agent
		_, pveErr := os.Stat("/etc/pve")
		qemuGa := FindProgram("qemu-ga")
		if pveErr != nil && qemuGa == "" {
			return info // Not Proxmox/QEMU
		}
	}

	if prod := strings.TrimSpace(string(product)); prod != "" {
		info["Product"] = prod
	}
	hostname, _ := os.Hostname()
	if matched, _ := regexp.MatchString(`^\w+-\d+$`, hostname); matched {
		parts := strings.Split(hostname, "-")
		if len(parts) >= 2 {
			info["VMID"] = parts[len(parts)-1]
		}
	}

	if data, err := os.ReadFile("/run/cloud-init/instance-data.json"); err == nil {
		var cloudInit map[string]interface{}
		if json.Unmarshal(data, &cloudInit) == nil {
			if ds, ok := cloudInit["ds"].(map[string]interface{}); ok {
				if meta, ok := ds["meta_data"].(map[string]interface{}); ok {
					if id, ok := meta["instance-id"].(string); ok {
						info["Instance ID"] = id
					}
				}
			}
		}
	}
	if bios, err := os.ReadFile("/sys/class/dmi/id/bios_vendor"); err == nil {
		info["BIOS Vendor"] = strings.TrimSpace(string(bios))
	}
	if serial, err := os.ReadFile("/sys/class/dmi/id/product_serial"); err == nil {
		s := strings.TrimSpace(string(serial))
		if s != "" && s != "None" {
			info["Serial/UUID"] = s
		}
	}
	if cpuInfo, err := os.ReadFile("/proc/cpuinfo"); err == nil {
		scanner := bufio.NewScanner(bytes.NewReader(cpuInfo))
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "model name") {
				parts := strings.SplitN(line, ":", 2)
				if len(parts) == 2 {
					info["CPU Model"] = strings.TrimSpace(parts[1])
					break
				}
			}
		}
	}

	return info
}

func installSplash(skin, configFile string) error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("get executable path: %w", err)
	}

	absPath, err := filepath.Abs(exePath)
	if err != nil {
		return fmt.Errorf("get absolute path: %w", err)
	}

	cmdArgs := absPath
	if configFile != "" {
		cmdArgs += fmt.Sprintf(" -config %s", configFile)
	} else if skin != "default" {
		cmdArgs += fmt.Sprintf(" -skin %s", skin)
	}
	var motdBuf bytes.Buffer
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	var cfg *Config
	if configFile != "" {
		cfg = loadConfig(configFile)
	} else if s, ok := skins[skin]; ok {
		cfg = s
	} else {
		cfg = defaultConfig()
	}
	displaySplash(cfg)

	_ = w.Close()
	os.Stdout = oldStdout
	_, _ = motdBuf.ReadFrom(r)

	// Write MOTD files (both locations for compatibility)
	if err := os.WriteFile("/etc/motd", motdBuf.Bytes(), 0644); err != nil {
		return fmt.Errorf("write /etc/motd: %w", err)
	}

	err = os.WriteFile("/run/motd.dynamic", motdBuf.Bytes(), 0644)
	if err != nil {
		fmt.Printf("Warning: unable to write /run/motd.dynamic: %v\n", err)
	}

	cronLine := fmt.Sprintf("*/20 * * * * root %s > /etc/motd 2>&1 && %s > /run/motd.dynamic 2>&1\n", cmdArgs, cmdArgs)
	cronFile := "/etc/cron.d/motd-skin"

	if err := os.WriteFile(cronFile, []byte(cronLine), 0644); err != nil {
		return fmt.Errorf("write cron file: %w", err)
	}

	// Enable PrintMotd in sshd_config if sshd exists
	if sshdPath := FindProgram("sshd"); sshdPath != "" {
		if err := enableSSHMotd(); err != nil {
			fmt.Printf("Warning: could not enable PrintMotd: %v\n", err)
		}
	}

	return nil
}

func enableSSHMotd() error {
	sshdConfig := "/etc/ssh/sshd_config"

	data, err := os.ReadFile(sshdConfig)
	if err != nil {
		return err
	}

	content := string(data)
	modified := false

	// Replace PrintMotd no with PrintMotd yes
	if strings.Contains(content, "PrintMotd") {
		newContent := regexp.MustCompile(`(?m)^#?\s*PrintMotd\s+no`).ReplaceAllString(content, "PrintMotd yes")
		if newContent != content {
			content = newContent
			modified = true
		}
	}

	if modified {
		if err := os.WriteFile(sshdConfig, []byte(content), 0644); err != nil {
			return err
		}
		fmt.Println("- Updated /etc/ssh/sshd_config: PrintMotd yes")

		// Reload sshd config
		systemctl := FindProgram("systemctl")
		pkill := FindProgram("pkill")

		reloaded := false
		if systemctl != "" {
			cmd := exec.Command(systemctl, "reload", "sshd")
			if err := cmd.Run(); err != nil {
				cmd = exec.Command(systemctl, "reload", "ssh")
				if err := cmd.Run(); err == nil {
					reloaded = true
				}
			} else {
				reloaded = true
			}
		}

		if !reloaded && pkill != "" {
			cmd := exec.Command(pkill, "-HUP", "sshd")
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("reload sshd: %w", err)
			}
		}
		fmt.Println("- Reloaded SSH service")
	}

	return nil
}
func FindProgram(pname string) string {

	PossibleDirs := []string{
		"/usr/bin", "/usr/sbin", "/usr/local/bin",
		"/usr/local/sbin", "/bin", "/sbin", "/usr/kerberos/bin", "/usr/libexec", "/usr/lib/openldap",
	}

	for _, dir := range PossibleDirs {
		tpath := fmt.Sprintf("%v/%v", dir, pname)
		if fileExists(tpath) {
			return tpath
		}

	}
	return ""
}
func fileExists(spath string) bool {
	if _, err := os.Stat(spath); os.IsNotExist(err) {
		return false
	} else {
		return true
	}
}
