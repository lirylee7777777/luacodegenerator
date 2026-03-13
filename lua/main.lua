local version = "1.0.0"

local args = { ... }

local initParam = args[1]
local LuaDir = initParam.LuaDir
local LuaFile = initParam.LuaFile

package.path =
    package.path
    .. [[;./lua/?.lua;]]
    .. [[;./lua/?/init.lua;]]
    .. LuaDir .. [[/?.lua;]]
    .. LuaDir .. [[/?/init.lua;]]

require("flag")
require("fmt")
require("json")
require("go_os")
require("parser")
require("generator")

local GoBindingGenerator = require(".goBindingGenerator")
local LuaDeclareGenerator = require(".luaDeclareGenerator")
local TemplateFuncMap = require(".templateFuncMap")

---@type os
local go_os = _G.go_os


-- 输出目录
local outputDir = flag.String("output", "", "Output directory for generated bindings")
-- 仅包含的类型/函数
local includeTypes = flag.String("include-types", "", "Comma-separated list of types to include (empty = all)")
local includeFuncs = flag.String("include-funcs", "", "Comma-separated list of functions to include (empty = all)")
-- 排除的类型/函数
local excludeTypes = flag.String("exclude-types", "", "Comma-separated list of types to exclude")
local excludeFuncs = flag.String("exclude-funcs", "", "Comma-separated list of functions to exclude")
-- 自定义模板目录
local templateDir = flag.String("template", "", "Custom template directory")
-- 详细输出
local verbose = flag.Bool("verbose", false, "Verbose output")
-- 版本
local showVersion = flag.Bool("version", false, "Show version information")
-- 创建json文件
local createJson = flag.Bool("json", false, "Create json file")

local function printUsage()
    fmt.Fprintf(go_os.Stderr, "Usage: luacodegenerator [options] <package-path>\n\n")
    fmt.Fprintf(go_os.Stderr, "Options:\n")
    flag.PrintDefaults()
    fmt.Fprintf(go_os.Stderr, "\nExamples:\n")
    fmt.Fprintf(go_os.Stderr, "  # Generate bindings for current package\n")
    fmt.Fprintf(go_os.Stderr, "  luacodegenerator ./mypkg\n\n")
    fmt.Fprintf(go_os.Stderr, "  # Specify output directory\n")
    fmt.Fprintf(go_os.Stderr, "  luacodegenerator -output bindings ./mypkg\n\n")
    fmt.Fprintf(go_os.Stderr, "  # Only bind specific types\n")
    fmt.Fprintf(go_os.Stderr, "  luacodegenerator -include-types MyType,AnotherType ./mypkg\n\n")
    fmt.Fprintf(go_os.Stderr, "  # Exclude specific functions\n")
    fmt.Fprintf(go_os.Stderr, "  luacodegenerator -exclude-funcs InternalFunc ./mypkg\n\n")
end

local function main()
    flag.Parse()

    if -showVersion then
        fmt.Printf("luacodegenerator version %s\n", version)
        return
    end

    if flag.NArg() < 1 then
        printUsage()
        return
    end

    local pkgPath = flag.Arg(0)
    if -verbose then
        fmt.Printf("Parsing package: %s\n", pkgPath)
    end

    -- 解析go包
    local parser = parser.NewParser()
    local result, err = parser:ParsePackage(pkgPath)
    if err ~= nil then
        fmt.Fprintf(go_os.Stderr, "Error parsing package: %v\n", err)
        return
    end

    local output = -outputDir
    if #output <= 0 then
        output = "./lua_bindings/lua_" .. result.Package.Name
    end

    if -createJson then
        -- 解析结果输出为json
        local content, err = json.Marshal(result)
        if err ~= nil then
            fmt.Println(err)
        end
        go_os.WriteFile(string.format("./%s/%s.json", output, result.Package.Name), content, 0777)
    end

    -- 代码生成配置
    local config = generator.GoTypeCreator.NewConfig({
        OutputDir = output,
        PackageName = result.Package.Name .. "_bindings",
        TemplateDir = -templateDir,
        ExcludeTypes = generator.ParseList(-excludeFuncs),
        ExcludeFuncs = generator.ParseList(-excludeFuncs),
        IncludeTypes = generator.ParseList(-includeTypes),
        IncludeFuncs = generator.ParseList(-includeFuncs),
    })

    -- 初始化生成器
    local generator, err = generator.NewGenerator(result, config)
    if err ~= nil then
        fmt.Fprintf(go_os.Stderr, "Error creating generator: %v\n", err)
        return
    end

    -- 加载生成函数
    GoBindingGenerator.Init(result.Package)
    TemplateFuncMap.GoBindingGenerator = GoBindingGenerator
    TemplateFuncMap.LuaDeclareGenerator = LuaDeclareGenerator
    local RegistTemplateFun = generator.RegistTemplateFun
    for k, v in pairs(TemplateFuncMap) do
        if type(v) == "function" then
            RegistTemplateFun(generator, k, v)
        end
    end

    -- 加载模板
    local err = generator:LoadTemplates(config.TemplateDir)
    if err ~= nil then
        fmt.Fprintf(go_os.Stderr, "Error load templates: %v\n", err)
        return
    end
    -- 生成go代码
    local err = generator:GenerateGoBindingFile({
        "types.tmpl",
        "loader.tmpl",
    })
    if err ~= nil then
        fmt.Fprintf(go_os.Stderr, "Generate go files error: %v\n", err)
        return
    end
    -- 生成lua代码
    local err = generator:GenerateLuaBindingFile({
        "declare.tmpl",
    })
    if err ~= nil then
        fmt.Fprintf(go_os.Stderr, "Generate lua files error: %v\n", err)
        return
    end
end

main()
