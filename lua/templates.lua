require("embed")
require("fs")
require("template")

local templates = {}

-- LoadTemplates 加载所有模板
function templates.LoadTemplates(TemplateFS, funcMap)
    local tmpl = template.New("lua"):Funcs(funcMap)

    -- 遍历嵌入的文件系统
    local err = fs.WalkDir(TemplateFS, ".", function(path, d, err)
        if err ~= nil then
            return nil
        end
        -- 跳过目录
        if d:IsDir() then
            return nil
        end
        -- 只处理 .tmpl 文件
        if #path > 5 and path:sub(-5) == ".tmpl" then
            -- 读取文件内容
            local content, err = TemplateFS:ReadFile(path)
            if err ~= nil then
                return err
            end
            -- 解析模板
            local _, err = tmpl:New(path):Parse(content)
            if err ~= nil then
                return err
            end
        end
    end)
    return tmpl, err
end

return templates
