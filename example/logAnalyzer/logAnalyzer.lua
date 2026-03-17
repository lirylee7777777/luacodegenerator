require("go_os")
require("go_io")
require("fmt")
require("filepath")
require("strings")
require("regexp")
require("time")

---@type os
local go_os = _G.go_os

---@type io
local go_io = _G.go_io

--- Configuration
local LOG_DIR = "./test_logs"
local ERROR_PATTERNS = {
	"ERROR",
	"FATAL",
	"PANIC",
	"CRITICAL"
}

--- Statistics table
local stats = {
	totalFiles = 0,
	totalErrors = 0,
	totalWarnings = 0,
	errorTypes = {},
	processingTime = 0
}

--- Compile regex patterns for error detection
local errorRegex = regexp.MustCompile("ERROR|FATAL|PANIC")
local warnRegex = regexp.MustCompile("WARN|WARNING")

--- processFile - Process a single log file
---@param path string The file path
---@param info os.FileInfo File information
local function processFile(path, info)
	if info:IsDir() then
		return nil
	end

	-- Only process .log files
	if filepath.Ext(path) ~= ".log" then
		return nil
	end

	fmt.Printf("📄 Processing: %s\n", filepath.Base(path))

	local file, err = go_os.Open(path)
	if err ~= nil then
		fmt.Printf("  ❌ Error opening file: %v\n", err)
		return err
	end

	-- Read file content
	local content, err = go_io.ReadAll(file)
	file:Close()

	if err ~= nil then
		fmt.Printf("  ❌ Error reading file: %v\n", err)
		return err
	end

	local text = content
	local lines = strings.Split(text, "\n")

	-- Analyze each line
	local fileErrors = 0
	local fileWarnings = 0

	for _, line in ipairs(lines) do
		-- Check for errors
		if errorRegex:MatchString(line) then
			fileErrors = fileErrors + 1
			stats.totalErrors = stats.totalErrors + 1

			-- Extract error type
			for _, pattern in ipairs(ERROR_PATTERNS) do
				if strings.Contains(line, pattern) then
					stats.errorTypes[pattern] = (stats.errorTypes[pattern] or 0) + 1
					break
				end
			end
		end

		-- Check for warnings
		if warnRegex:MatchString(line) then
			fileWarnings = fileWarnings + 1
			stats.totalWarnings = stats.totalWarnings + 1
		end
	end

	fmt.Printf("  ✓ Found %d errors, %d warnings\n", fileErrors, fileWarnings)
	stats.totalFiles = stats.totalFiles + 1

	return nil
end

--- generateReport - Generate summary report
local function generateReport()
	fmt.Println("\n" .. strings.Repeat("=", 60))
	fmt.Println("📊 LOG ANALYSIS REPORT")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Files processed: %d\n", stats.totalFiles)
	fmt.Printf("Total errors: %d\n", stats.totalErrors)
	fmt.Printf("Total warnings: %d\n", stats.totalWarnings)
	fmt.Printf("Processing time: %.2f seconds\n", stats.processingTime)

	if stats.totalErrors > 0 then
		fmt.Println("\n🔴 Error Breakdown:")
		for errType, count in pairs(stats.errorTypes) do
			fmt.Printf("  %s: %d\n", errType, count)
		end
	end

	if stats.totalWarnings > 0 then
		fmt.Println("\n⚠️  Warning Summary:")
		fmt.Printf("  Total warnings across all files: %d\n", stats.totalWarnings)
	end

	if stats.totalErrors == 0 and stats.totalWarnings == 0 then
		fmt.Println("\n✅ No errors or warnings found!")
	end

	fmt.Println(strings.Repeat("=", 60))
end

--- main - Main entry point
local function main()
	-- Get command line arguments
	local args = go_os.Args
	local targetDir = LOG_DIR

	if #args > 1 then
		targetDir = args[2]
	end

	fmt.Println("🔍 Log File Analyzer")
	fmt.Printf("Target directory: %s\n\n", targetDir)

	-- Check if directory exists
	local path, err = filepath.Abs(targetDir)
	if err ~= nil then
		fmt.Printf("❌ Error resolving path: %v\n", err)
		os.Exit(1)
	end

	-- Start timer
	local startTime = time.Now()

	-- Walk directory tree
	local walkErr = filepath.Walk(path, function(path, info, err)
		if err ~= nil then
			fmt.Printf("⚠️  Error accessing path %s: %v\n", path, err)
			return nil
		end

		return processFile(path, info)
	end)

	if walkErr ~= nil then
		fmt.Printf("❌ Error walking directory: %v\n", walkErr)
		os.Exit(1)
	end

	-- Calculate processing time
	local endTime = time.Now()
	local subTime = endTime:Sub(startTime)
	local duration = time.Duration.New(subTime)
	stats.processingTime = duration:Seconds()

	-- Generate report
	generateReport()
end

main()
