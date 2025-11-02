# 🚀 Advanced Subdomain Fuzzer

**Ultra-fast automated subdomain discovery and directory fuzzing tool written in Go**

## ✨ Features

### 🔍 **Phase 1: Subdomain Enumeration**
- ✅ Integrates with multiple tools:
  - **subfinder** - Fast passive subdomain discovery
  - **amass** - In-depth DNS enumeration
  - **assetfinder** - Find domains and subdomains
  - **findomain** - Cross-platform subdomain enumerator
- ✅ Concurrent execution of all tools
- ✅ Automatic deduplication
- ✅ Sorted and saved to `subdomains.txt`

### ⚡ **Phase 2: Directory Fuzzing**
- ✅ Ultra-fast ffuf integration with optimized settings
- ✅ **Both HTTP and HTTPS** testing for each subdomain
- ✅ **All HTTP response codes** displayed (not just 200)
- ✅ **Green colored output** for 200 OK responses
- ✅ Verbose mode with detailed logging
- ✅ Automatic result consolidation
- ✅ JSON output for easy parsing

### 🎯 **Optimized FFUF Configuration**
```bash
- Match all codes: -mc all
- High threads: -t 300 (default)
- Auto-calibration: -ac (reduces false positives)
- Recursion enabled: depth 1
- Multiple extensions: .php, .html, .js, .txt, .json, .xml, .asp, .aspx, .jsp, .bak, .old, .zip, .tar.gz
- No rate limiting: Maximum speed
- Custom headers: Realistic User-Agent
- Stop on errors: -se
```

## 📦 Installation

### Prerequisites

Install required tools:

```bash
# Subfinder
go install -v github.com/projectdiscovery/subfinder/v2/cmd/subfinder@latest

# Amass
go install -v github.com/owasp-amass/amass/v3/...@master

# Assetfinder
go install github.com/tomnomnom/assetfinder@latest

# Findomain
# Download from: https://github.com/Findomain/Findomain/releases

# FFUF
go install github.com/ffuf/ffuf@latest
```

### Build Fuzzer

```bash
cd "c:\Users\kannapi64x\Desktop\interntest\BBP TOOLS\fuzzer1"
go build fuzzer.go
```

## 🚀 Usage

### **Method 1: Full Automation (Enumeration + Fuzzing)**

```bash
# Run all tools and fuzz
fuzzer -d example.com -enum

# Specify which tools to use
fuzzer -d example.com -enum -tools subfinder,assetfinder,findomain

# Custom threads and verbose output
fuzzer -d example.com -enum -t 500 -v
```

### **Method 2: Fuzz Existing Subdomains**

```bash
# Use existing subdomain list
fuzzer -s subdomains.txt -w wordlist.txt

# High-speed fuzzing with 500 threads
fuzzer -s subdomains.txt -w wordlist.txt -t 500

# Verbose mode to see all requests
fuzzer -s subdomains.txt -w wordlist.txt -v
```

### **Method 3: Custom Configuration**

```bash
# Custom output directory and timeout
fuzzer -s subdomains.txt -w wordlist.txt -o results -timeout 10

# Maximum speed with verbose output
fuzzer -s subdomains.txt -w wordlist.txt -t 1000 -v
```

## 📋 Command-Line Flags

| Flag | Description | Default |
|------|-------------|---------|
| `-d` | Target domain for enumeration | - |
| `-s` | Subdomain file (skip enumeration) | - |
| `-w` | Wordlist file for fuzzing | wordlist.txt |
| `-o` | Output directory | fuzzer_output |
| `-t` | Threads for ffuf | 300 |
| `-timeout` | Request timeout in seconds | 5 |
| `-v` | Verbose output | false |
| `-enum` | Run subdomain enumeration | false |
| `-tools` | Tools to use (comma-separated) | subfinder,assetfinder |

## 📊 Output Structure

```
fuzzer_output/
├── subdomains.txt              # Deduplicated subdomains
├── subfinder_output.txt        # Subfinder results
├── assetfinder_output.txt      # Assetfinder results
├── amass_output.txt            # Amass results
├── findomain_output.txt        # Findomain results
├── ffuf_results/               # Individual ffuf outputs
│   ├── sub1.example.com_https_ffuf.json
│   ├── sub1.example.com_http_ffuf.json
│   ├── sub2.example.com_https_ffuf.json
│   └── sub2.example.com_http_ffuf.json
└── all_findings.txt            # Consolidated results
```

## 🎨 Output Examples

### Terminal Output

```
╔═══════════════════════════════════════════════════════════╗
║                    FUZZER v1.0                            ║
║         Advanced Subdomain Discovery & Fuzzing Tool       ║
╚═══════════════════════════════════════════════════════════╝

[+] PHASE 1: SUBDOMAIN ENUMERATION
============================================================
[*] Running subfinder for example.com...
[*] Running assetfinder for example.com...
[✓] subfinder found 45 subdomains
[✓] assetfinder found 32 subdomains

[*] Removing duplicates...
[✓] Total unique subdomains: 58
[✓] Saved to: fuzzer_output/subdomains.txt

[+] PHASE 2: DIRECTORY FUZZING
============================================================
[*] Total subdomains to fuzz: 58
[*] Wordlist: wordlist.txt
[*] Threads per target: 300
[*] Testing both HTTP and HTTPS for each subdomain

[1/58] Processing: api.example.com
[→] Fuzzing: https://api.example.com/FUZZ

╔══════════════════════════════════════════════════════════╗
║  ✓ HITS FOUND: https://api.example.com                   ║
╚══════════════════════════════════════════════════════════╝
  [200 OK]: 15 endpoints
  [301/302 Redirect]: 5 endpoints
  [403 Forbidden]: 3 endpoints
  📁 Full report: fuzzer_output/ffuf_results/api.example.com_https_ffuf.json

[→] Fuzzing: http://api.example.com/FUZZ
  [✗] No results found

[2/58] Processing: admin.example.com
...

[✓] FUZZING COMPLETE!
[*] Successful fuzzes: 87/116
[*] Results saved to: fuzzer_output/ffuf_results

[*] Consolidating results...
[✓] Consolidated report: fuzzer_output/all_findings.txt
[✓] Total targets with findings: 43

╔══════════════════════════════════════════════════════════╗
║  FUZZING AUTOMATION COMPLETE!                            ║
╚══════════════════════════════════════════════════════════╝
[⏱] Total time: 5m23s
[📁] Output directory: fuzzer_output
```

## 🎯 Workflow Example

### Complete Bug Bounty Recon + Fuzzing

```bash
# Step 1: Run full automation
fuzzer -d hackerone.com -enum -tools subfinder,assetfinder,findomain -t 500 -v

# Step 2: Check results
cat fuzzer_output/subdomains.txt
cat fuzzer_output/all_findings.txt

# Step 3: Review JSON files for detailed analysis
ls fuzzer_output/ffuf_results/
```

### Custom Workflow

```bash
# 1. Manual subdomain collection
subfinder -d example.com -o subs1.txt
assetfinder --subs-only example.com > subs2.txt
cat subs1.txt subs2.txt > all_subs.txt

# 2. Deduplicate manually or let fuzzer do it
sort -u all_subs.txt > subdomains.txt

# 3. Run fuzzer on collected subdomains
fuzzer -s subdomains.txt -w wordlist.txt -t 500 -v
```

## 🔥 Performance Tips

### Speed Optimization

1. **High Thread Count**
   ```bash
   fuzzer -s subs.txt -t 1000  # Maximum speed
   ```

2. **Smaller Wordlist**
   ```bash
   # Use top 10k instead of 300k+ entries
   head -10000 wordlist.txt > small_wordlist.txt
   fuzzer -s subs.txt -w small_wordlist.txt -t 500
   ```

3. **Limit Concurrent FFUF Processes**
   - Tool limits to 5 concurrent ffuf processes
   - Adjust semaphore in code if needed

4. **Reduce Timeout**
   ```bash
   fuzzer -s subs.txt -timeout 3  # Faster but may miss slow servers
   ```

### False Positive Reduction

The tool uses:
- ✅ **Auto-calibration** (`-ac` flag in ffuf)
- ✅ **Stop on errors** (`-se` flag)
- ✅ **Smart filtering** of spurious responses

## 🎨 Color Coding

| Color | Meaning |
|-------|---------|
| 🟢 **Green** | Success, 200 OK responses |
| 🟡 **Yellow** | Warnings, info messages |
| 🔵 **Blue** | Processing, current action |
| 🔴 **Red** | Errors, failures |
| 🔷 **Cyan** | Banners, summaries |

## 📝 HTTP Status Codes Displayed

Unlike standard ffuf usage (only 200), this tool shows **ALL response codes**:

- **200 OK** - ✅ Success (Green)
- **301/302** - ⚠️ Redirects (Yellow)
- **401** - 🔒 Unauthorized (Yellow)
- **403** - 🚫 Forbidden (Yellow)
- **500** - ❌ Server Error (Red)
- **All others** - Logged in JSON

## 🛠️ Troubleshooting

### Tools Not Found

```bash
# Check if tools are in PATH
which subfinder
which assetfinder
which ffuf

# Add Go bin to PATH
export PATH=$PATH:$(go env GOPATH)/bin
```

### Permission Errors

```bash
# Run with appropriate permissions
chmod +x fuzzer
./fuzzer -s subdomains.txt
```

### FFUF Not Fuzzing

- Ensure ffuf is installed: `ffuf -h`
- Check wordlist exists: `ls -la wordlist.txt`
- Verify subdomain file format (one subdomain per line)

### No Results Found

- Try with `-v` flag to see detailed output
- Check if targets are reachable
- Verify wordlist has valid paths
- Test with smaller wordlist first

## 🎓 Advanced Usage

### Custom FFUF Arguments

Edit the `runFFUF` function in `fuzzer.go` to add custom flags:

```go
args := []string{
    "-u", target,
    "-w", wordlist,
    "-mc", "all",
    "-H", "Authorization: Bearer YOUR_TOKEN",  // Add custom header
    "-maxtime", "300",  // Max time per host
    // Add more flags as needed
}
```

### Multiple Wordlists

```bash
# Fuzz with different wordlists
fuzzer -s subs.txt -w common.txt -o results1
fuzzer -s subs.txt -w medium.txt -o results2
fuzzer -s subs.txt -w large.txt -o results3
```

### Integration with Other Tools

```bash
# Pipe to other tools
cat fuzzer_output/all_findings.txt | grep "200 OK" | your_tool

# Extract URLs from JSON
jq '.results[] | select(.status==200) | .url' fuzzer_output/ffuf_results/*.json
```

## 📚 Best Practices

1. **Start Small**: Test with 5-10 subdomains first
2. **Use Rate Limiting**: Respect target servers
3. **Monitor Resources**: High thread counts use CPU/memory
4. **Save Everything**: Keep all JSON files for later analysis
5. **Combine Tools**: Use multiple enumeration tools for better coverage
6. **Regular Updates**: Keep ffuf and enumeration tools updated

## 🔐 Security Notes

- ⚠️ **Only test authorized targets**
- ⚠️ **Respect rate limits and robots.txt**
- ⚠️ **Don't run on production without permission**
- ⚠️ **High thread counts can be considered DoS**

## 🤝 Contributing

Feel free to:
- Add more enumeration tools
- Optimize ffuf parameters
- Improve result parsing
- Add new features

## 📜 License

This tool is for **educational and authorized testing purposes only**.

---

**Version**: 1.0  
**Author**: Bug Bounty Automation  
**Date**: November 2, 2025
