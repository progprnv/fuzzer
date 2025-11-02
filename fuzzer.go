package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	RED    = "\033[31m"
	GREEN  = "\033[32m"
	YELLOW = "\033[33m"
	BLUE   = "\033[34m"
	CYAN   = "\033[36m"
	RESET  = "\033[0m"
	BOLD   = "\033[1m"
)

type FuzzResult struct {
	Subdomain  string
	Protocol   string
	StatusCode int
	Path       string
	Success    bool
	Output     string
}

type Config struct {
	SubdomainFile string
	WordlistFile  string
	OutputDir     string
	Threads       int
	Timeout       int
	Verbose       bool
	RunTools      bool
	ToolsList     []string
}

func printBanner() {
	banner := `
╔═══════════════════════════════════════════════════════════╗
║                                                           ║
║     ███████╗██╗   ██╗███████╗███████╗███████╗██████╗     ║
║     ██╔════╝██║   ██║╚══███╔╝╚══███╔╝██╔════╝██╔══██╗    ║
║     █████╗  ██║   ██║  ███╔╝   ███╔╝ █████╗  ██████╔╝    ║
║     ██╔══╝  ██║   ██║ ███╔╝   ███╔╝  ██╔══╝  ██╔══██╗    ║
║     ██║     ╚██████╔╝███████╗███████╗███████╗██║  ██║    ║
║     ╚═╝      ╚═════╝ ╚══════╝╚══════╝╚══════╝╚═╝  ╚═╝    ║
║                                                           ║
║         Advanced Subdomain Discovery & Fuzzing Tool      ║
║                     Version 1.0                          ║
╚═══════════════════════════════════════════════════════════╝
`
	fmt.Printf("%s%s%s\n", CYAN, banner, RESET)
}

func fileExists(filename string) bool {
	_, err := os.Stat(filename)
	return !os.IsNotExist(err)
}

func readLines(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines, scanner.Err()
}

func writeLines(filename string, lines []string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	for _, line := range lines {
		fmt.Fprintln(writer, line)
	}
	return writer.Flush()
}

func removeDuplicates(elements []string) []string {
	encountered := make(map[string]bool)
	var result []string

	for _, element := range elements {
		if !encountered[element] {
			encountered[element] = true
			result = append(result, element)
		}
	}
	return result
}

func runSubfinderCommand(domain string, outputFile string) error {
	fmt.Printf("%s[*] Running subfinder for %s...%s\n", YELLOW, domain, RESET)
	cmd := exec.Command("subfinder", "-d", domain, "-o", outputFile, "-silent")
	return cmd.Run()
}

func runAmassCommand(domain string, outputFile string) error {
	fmt.Printf("%s[*] Running amass for %s...%s\n", YELLOW, domain, RESET)
	cmd := exec.Command("amass", "enum", "-passive", "-d", domain, "-o", outputFile)
	return cmd.Run()
}

func runAssetfinderCommand(domain string, outputFile string) error {
	fmt.Printf("%s[*] Running assetfinder for %s...%s\n", YELLOW, domain, RESET)
	cmd := exec.Command("bash", "-c", fmt.Sprintf("assetfinder --subs-only %s > %s", domain, outputFile))
	return cmd.Run()
}

func runFinddomainCommand(domain string, outputFile string) error {
	fmt.Printf("%s[*] Running findomain for %s...%s\n", YELLOW, domain, RESET)
	cmd := exec.Command("findomain", "-t", domain, "-u", outputFile)
	return cmd.Run()
}

func collectSubdomains(domain string, outputDir string, tools []string) (string, error) {
	fmt.Printf("\n%s%s[+] PHASE 1: SUBDOMAIN ENUMERATION%s%s\n", BOLD, CYAN, RESET, RESET)
	fmt.Println(strings.Repeat("=", 60))

	var allSubdomains []string
	var mu sync.Mutex
	var wg sync.WaitGroup

	toolFuncs := map[string]func(string, string) error{
		"subfinder":   runSubfinderCommand,
		"amass":       runAmassCommand,
		"assetfinder": runAssetfinderCommand,
		"findomain":   runFinddomainCommand,
	}

	for _, tool := range tools {
		if toolFunc, exists := toolFuncs[tool]; exists {
			wg.Add(1)
			go func(toolName string, fn func(string, string) error) {
				defer wg.Done()
				outputFile := filepath.Join(outputDir, fmt.Sprintf("%s_output.txt", toolName))

				err := fn(domain, outputFile)
				if err != nil {
					fmt.Printf("%s[!] Error running %s: %v%s\n", RED, toolName, err, RESET)
					return
				}

				subs, err := readLines(outputFile)
				if err == nil {
					mu.Lock()
					allSubdomains = append(allSubdomains, subs...)
					mu.Unlock()
					fmt.Printf("%s[✓] %s found %d subdomains%s\n", GREEN, toolName, len(subs), RESET)
				}
			}(tool, toolFunc)
		}
	}

	wg.Wait()

	// Remove duplicates
	fmt.Printf("\n%s[*] Removing duplicates...%s\n", YELLOW, RESET)
	uniqueSubdomains := removeDuplicates(allSubdomains)
	sort.Strings(uniqueSubdomains)

	// Save to subdomains.txt
	subdomainsFile := filepath.Join(outputDir, "subdomains.txt")
	err := writeLines(subdomainsFile, uniqueSubdomains)
	if err != nil {
		return "", err
	}

	fmt.Printf("%s[✓] Total unique subdomains: %d%s\n", GREEN, len(uniqueSubdomains), RESET)
	fmt.Printf("%s[✓] Saved to: %s%s\n", GREEN, subdomainsFile, RESET)

	return subdomainsFile, nil
}

func runFFUF(subdomain, protocol, wordlist, outputDir string, threads, timeout int, verbose bool) (*FuzzResult, error) {
	target := fmt.Sprintf("%s://%s/FUZZ", protocol, subdomain)
	outputFile := filepath.Join(outputDir, fmt.Sprintf("%s_%s_ffuf.json", subdomain, protocol))

	// Ultra-fast ffuf configuration
	args := []string{
		"-u", target,
		"-w", wordlist,
		"-mc", "all", // Match all codes to see everything
		"-t", fmt.Sprintf("%d", threads),
		"-timeout", fmt.Sprintf("%d", timeout),
		"-ac", // Auto-calibration for reduced false positives
		"-s",  // Silent mode (we'll parse JSON)
		"-o", outputFile,
		"-of", "json",
		"-recursion",        // Enable recursion
		"-recursion-depth", "1",
		"-e", ".php,.html,.js,.txt,.json,.xml,.asp,.aspx,.jsp,.bak,.old,.zip,.tar.gz", // Extensions
		"-ic", // Ignore comments in wordlist
		"-H", "User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
		"-H", "Accept: */*",
		"-se", // Stop on spurious errors
		"-rate", "0", // No rate limiting for maximum speed
	}

	if verbose {
		fmt.Printf("\n%s%s[→] Fuzzing: %s%s\n", BOLD, BLUE, target, RESET)
	}

	cmd := exec.Command("ffuf", args...)
	output, err := cmd.CombinedOutput()

	result := &FuzzResult{
		Subdomain: subdomain,
		Protocol:  protocol,
		Output:    string(output),
	}

	if err != nil {
		result.Success = false
		return result, nil // Don't return error, just mark as failed
	}

	result.Success = true

	// Parse and display results
	if fileExists(outputFile) {
		displayFFUFResults(outputFile, subdomain, protocol, verbose)
	}

	return result, nil
}

func displayFFUFResults(jsonFile, subdomain, protocol string, verbose bool) {
	content, err := os.ReadFile(jsonFile)
	if err != nil {
		return
	}

	outputStr := string(content)

	// Check if any results found
	if strings.Contains(outputStr, `"results":[`) && !strings.Contains(outputStr, `"results":[]`) {
		fmt.Printf("\n%s╔══════════════════════════════════════════════════════════╗%s\n", GREEN, RESET)
		fmt.Printf("%s║  ✓ HITS FOUND: %s://%s%s\n", GREEN, protocol, subdomain, RESET)
		fmt.Printf("%s╚══════════════════════════════════════════════════════════╝%s\n", GREEN, RESET)

		// Display summary
		count200 := strings.Count(outputStr, `"status":200`)
		count301 := strings.Count(outputStr, `"status":301`)
		count302 := strings.Count(outputStr, `"status":302`)
		count403 := strings.Count(outputStr, `"status":403`)
		count401 := strings.Count(outputStr, `"status":401`)
		count500 := strings.Count(outputStr, `"status":500`)

		if count200 > 0 {
			fmt.Printf("  %s[200 OK]%s: %d endpoints\n", GREEN, RESET, count200)
		}
		if count301 > 0 || count302 > 0 {
			fmt.Printf("  %s[301/302 Redirect]%s: %d endpoints\n", YELLOW, RESET, count301+count302)
		}
		if count403 > 0 {
			fmt.Printf("  %s[403 Forbidden]%s: %d endpoints\n", YELLOW, RESET, count403)
		}
		if count401 > 0 {
			fmt.Printf("  %s[401 Unauthorized]%s: %d endpoints\n", YELLOW, RESET, count401)
		}
		if count500 > 0 {
			fmt.Printf("  %s[500 Server Error]%s: %d endpoints\n", RED, RESET, count500)
		}

		fmt.Printf("  %s📁 Full report: %s%s\n\n", CYAN, jsonFile, RESET)
	} else {
		if verbose {
			fmt.Printf("  %s[✗] No results found%s\n", RED, RESET)
		}
	}
}

func fuzzSubdomains(subdomainsFile, wordlist, outputDir string, threads, timeout int, verbose bool) error {
	fmt.Printf("\n%s%s[+] PHASE 2: DIRECTORY FUZZING%s%s\n", BOLD, CYAN, RESET, RESET)
	fmt.Println(strings.Repeat("=", 60))

	subdomains, err := readLines(subdomainsFile)
	if err != nil {
		return err
	}

	fmt.Printf("%s[*] Total subdomains to fuzz: %d%s\n", YELLOW, len(subdomains), RESET)
	fmt.Printf("%s[*] Wordlist: %s%s\n", YELLOW, wordlist, RESET)
	fmt.Printf("%s[*] Threads per target: %d%s\n", YELLOW, threads, RESET)
	fmt.Printf("%s[*] Testing both HTTP and HTTPS for each subdomain%s\n\n", YELLOW, RESET)

	// Create ffuf output directory
	ffufDir := filepath.Join(outputDir, "ffuf_results")
	os.MkdirAll(ffufDir, 0755)

	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 5) // Limit concurrent ffuf processes

	successCount := 0
	var mu sync.Mutex

	for i, subdomain := range subdomains {
		fmt.Printf("%s[%d/%d] Processing: %s%s\n", BLUE, i+1, len(subdomains), subdomain, RESET)

		// Test both HTTP and HTTPS
		for _, protocol := range []string{"https", "http"} {
			wg.Add(1)
			semaphore <- struct{}{} // Acquire semaphore

			go func(sub, proto string) {
				defer wg.Done()
				defer func() { <-semaphore }() // Release semaphore

				result, _ := runFFUF(sub, proto, wordlist, ffufDir, threads, timeout, verbose)
				if result != nil && result.Success {
					mu.Lock()
					successCount++
					mu.Unlock()
				}
			}(subdomain, protocol)
		}
	}

	wg.Wait()

	fmt.Printf("\n%s%s[✓] FUZZING COMPLETE!%s%s\n", BOLD, GREEN, RESET, RESET)
	fmt.Printf("%s[*] Successful fuzzes: %d/%d%s\n", GREEN, successCount, len(subdomains)*2, RESET)
	fmt.Printf("%s[*] Results saved to: %s%s\n", GREEN, ffufDir, RESET)

	// Consolidate results
	consolidateResults(ffufDir, outputDir)

	return nil
}

func consolidateResults(ffufDir, outputDir string) {
	fmt.Printf("\n%s[*] Consolidating results...%s\n", YELLOW, RESET)

	consolidatedFile := filepath.Join(outputDir, "all_findings.txt")
	file, err := os.Create(consolidatedFile)
	if err != nil {
		fmt.Printf("%s[!] Error creating consolidated file: %v%s\n", RED, err, RESET)
		return
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	writer.WriteString("# FFUF Fuzzing Results - All Findings\n")
	writer.WriteString(fmt.Sprintf("# Generated: %s\n\n", time.Now().Format("2006-01-02 15:04:05")))

	// Read all JSON files
	files, _ := filepath.Glob(filepath.Join(ffufDir, "*.json"))
	totalFindings := 0

	for _, jsonFile := range files {
		content, err := os.ReadFile(jsonFile)
		if err != nil {
			continue
		}

		outputStr := string(content)
		if strings.Contains(outputStr, `"results":[`) && !strings.Contains(outputStr, `"results":[]`) {
			basename := filepath.Base(jsonFile)
			writer.WriteString(fmt.Sprintf("\n## %s\n", basename))
			writer.WriteString(fmt.Sprintf("File: %s\n\n", jsonFile))
			totalFindings++
		}
	}

	writer.Flush()

	fmt.Printf("%s[✓] Consolidated report: %s%s\n", GREEN, consolidatedFile, RESET)
	fmt.Printf("%s[✓] Total targets with findings: %d%s\n", GREEN, totalFindings, RESET)
}

func main() {
	printBanner()

	// Parse flags
	domain := flag.String("d", "", "Target domain (for subdomain enumeration)")
	subdomainFile := flag.String("s", "", "Subdomain file (skip enumeration)")
	wordlist := flag.String("w", "wordlist.txt", "Wordlist file for fuzzing")
	outputDir := flag.String("o", "fuzzer_output", "Output directory")
	threads := flag.Int("t", 300, "Threads for ffuf")
	timeout := flag.Int("timeout", 5, "Timeout for requests (seconds)")
	verbose := flag.Bool("v", false, "Verbose output")
	runTools := flag.Bool("enum", false, "Run subdomain enumeration tools")
	tools := flag.String("tools", "subfinder,assetfinder", "Comma-separated list of tools (subfinder,amass,assetfinder,findomain)")

	flag.Parse()

	// Validate inputs
	if *domain == "" && *subdomainFile == "" {
		fmt.Printf("%s[!] Error: Provide either -d (domain) or -s (subdomain file)%s\n", RED, RESET)
		fmt.Println("\nUsage:")
		fmt.Println("  fuzzer -d example.com -enum                    # Run enumeration then fuzz")
		fmt.Println("  fuzzer -s subdomains.txt -w wordlist.txt       # Fuzz existing subdomains")
		fmt.Println("  fuzzer -d example.com -enum -tools subfinder,amass  # Specify tools")
		fmt.Println("\nFlags:")
		flag.PrintDefaults()
		os.Exit(1)
	}

	// Create output directory
	os.MkdirAll(*outputDir, 0755)

	var finalSubdomainFile string
	var err error

	// Phase 1: Subdomain Enumeration (if requested)
	if *runTools && *domain != "" {
		toolsList := strings.Split(*tools, ",")
		finalSubdomainFile, err = collectSubdomains(*domain, *outputDir, toolsList)
		if err != nil {
			fmt.Printf("%s[!] Error collecting subdomains: %v%s\n", RED, err, RESET)
			os.Exit(1)
		}
	} else if *subdomainFile != "" {
		if !fileExists(*subdomainFile) {
			fmt.Printf("%s[!] Error: Subdomain file not found: %s%s\n", RED, *subdomainFile, RESET)
			os.Exit(1)
		}
		finalSubdomainFile = *subdomainFile
		fmt.Printf("%s[✓] Using existing subdomain file: %s%s\n", GREEN, finalSubdomainFile, RESET)
	} else {
		fmt.Printf("%s[!] Error: Use -enum flag to run subdomain enumeration%s\n", RED, RESET)
		os.Exit(1)
	}

	// Check wordlist
	if !fileExists(*wordlist) {
		fmt.Printf("%s[!] Error: Wordlist not found: %s%s\n", RED, *wordlist, RESET)
		os.Exit(1)
	}

	// Phase 2: Fuzzing
	startTime := time.Now()
	err = fuzzSubdomains(finalSubdomainFile, *wordlist, *outputDir, *threads, *timeout, *verbose)
	if err != nil {
		fmt.Printf("%s[!] Error during fuzzing: %v%s\n", RED, err, RESET)
		os.Exit(1)
	}

	duration := time.Since(startTime)
	fmt.Printf("\n%s%s╔══════════════════════════════════════════════════════════╗%s\n", BOLD, GREEN, RESET)
	fmt.Printf("%s%s║  FUZZING AUTOMATION COMPLETE!%s\n", BOLD, GREEN, RESET)
	fmt.Printf("%s%s╚══════════════════════════════════════════════════════════╝%s\n", BOLD, GREEN, RESET)
	fmt.Printf("%s[⏱] Total time: %s%s\n", CYAN, duration.Round(time.Second), RESET)
	fmt.Printf("%s[📁] Output directory: %s%s\n", CYAN, *outputDir, RESET)
}
