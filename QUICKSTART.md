# 🚀 Quick Start Guide

## ⚡ Fastest Way to Get Started

### 1️⃣ **Build the Tool**

```powershell
cd "c:\Users\kannapi64x\Desktop\interntest\BBP TOOLS\fuzzer1"
go build fuzzer.go
```

### 2️⃣ **Choose Your Method**

#### **Method A: Full Automation** (Recommended)
```powershell
# Run subdomain enumeration + fuzzing in one command
.\fuzzer.exe -d example.com -enum -v
```

#### **Method B: Use Existing Subdomains**
```powershell
# Already have subdomains.txt? Just fuzz them!
.\fuzzer.exe -s subdomains.txt -w wordlist.txt -v
```

## 📋 Common Commands

### **Bug Bounty Full Scan**
```powershell
.\fuzzer.exe -d hackerone.com -enum -tools subfinder,assetfinder,findomain -t 500 -v
```

### **Fast Scan (High Speed)**
```powershell
.\fuzzer.exe -s subdomains.txt -w wordlist.txt -t 1000
```

### **Conservative Scan (Lower False Positives)**
```powershell
.\fuzzer.exe -s subdomains.txt -w wordlist.txt -t 100 -timeout 10
```

## 🎯 What You'll Get

After running, check these files:

```powershell
# View found subdomains
cat fuzzer_output\subdomains.txt

# View all findings summary
cat fuzzer_output\all_findings.txt

# View detailed JSON results
ls fuzzer_output\ffuf_results\
```

## 🔥 Pro Tips

1. **Start with subfinder only** (fastest)
   ```powershell
   .\fuzzer.exe -d target.com -enum -tools subfinder -t 500
   ```

2. **Use smaller wordlist for testing**
   ```powershell
   # Create test wordlist
   Get-Content wordlist.txt | Select-Object -First 1000 > test_wordlist.txt
   .\fuzzer.exe -s subdomains.txt -w test_wordlist.txt
   ```

3. **Check verbose output for debugging**
   ```powershell
   .\fuzzer.exe -s subdomains.txt -v
   ```

## ✅ Expected Output

```
╔═══════════════════════════════════════════════════════════╗
║              FUZZER - Advanced Fuzzing Tool               ║
╚═══════════════════════════════════════════════════════════╝

[+] PHASE 1: SUBDOMAIN ENUMERATION
============================================================
[*] Running subfinder for example.com...
[✓] subfinder found 45 subdomains
[✓] Total unique subdomains: 45
[✓] Saved to: fuzzer_output\subdomains.txt

[+] PHASE 2: DIRECTORY FUZZING
============================================================
[*] Total subdomains to fuzz: 45
[*] Threads per target: 300
[*] Testing both HTTP and HTTPS for each subdomain

[1/45] Processing: api.example.com
[→] Fuzzing: https://api.example.com/FUZZ

╔══════════════════════════════════════════════════════════╗
║  ✓ HITS FOUND: https://api.example.com                   ║
╚══════════════════════════════════════════════════════════╝
  [200 OK]: 12 endpoints
  [403 Forbidden]: 2 endpoints
  📁 Full report: fuzzer_output\ffuf_results\api.example.com_https_ffuf.json
```

## 🛑 Troubleshooting

### Problem: "Tool not found"
**Solution**: Install required tools first
```powershell
go install github.com/projectdiscovery/subfinder/v2/cmd/subfinder@latest
go install github.com/tomnomnom/assetfinder@latest
go install github.com/ffuf/ffuf@latest
```

### Problem: "No results found"
**Solution**: 
- Use `-v` flag to see what's happening
- Test with smaller wordlist
- Verify targets are reachable

### Problem: "Too slow"
**Solution**: 
- Increase threads: `-t 1000`
- Use smaller wordlist
- Reduce timeout: `-timeout 3`

## 🎓 Next Steps

1. ✅ Read full README.md for all features
2. ✅ Customize ffuf parameters in code
3. ✅ Integrate with your bug bounty workflow
4. ✅ Parse JSON results with jq or custom scripts

---

**Ready to start fuzzing? Run your first scan now! 🚀**
