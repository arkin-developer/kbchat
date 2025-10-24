package utils

import (
	"reflect"
	"strings"

	"github.com/cloudwego/eino/schema"
)

// ToolTag 工具标签结构
type ToolTag struct {
	Name        string `tool:"name"`     // 工具名称
	Description string `tool:"desc"`     // 工具描述
	Required    bool   `tool:"required"` // 是否必需
}

// ParamTag 参数标签结构
type ParamTag struct {
	Type        string `param:"type"`     // 参数类型
	Description string `param:"desc"`     // 参数描述
	Required    bool   `param:"required"` // 是否必需
}

// CreateToolInfoFromStruct 从结构体创建 ToolInfo
func CreateToolInfoFromStruct(toolStruct interface{}) *schema.ToolInfo {
	return CreateToolInfoFromStructWithName(toolStruct, "", "")
}

// CreateToolInfoFromStructWithName 从结构体创建 ToolInfo，支持自定义名称和描述
func CreateToolInfoFromStructWithName(toolStruct interface{}, name, description string) *schema.ToolInfo {
	t := reflect.TypeOf(toolStruct)

	// 获取工具级别的标签
	toolTag := extractToolTag(t)

	// 如果提供了自定义名称和描述，使用它们
	if name != "" {
		toolTag.Name = name
	}
	if description != "" {
		toolTag.Description = description
	}

	// 构建参数映射
	params := make(map[string]*schema.ParameterInfo)
	required := make([]string, 0)

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		paramTag := extractParamTag(field)

		// 跳过非导出字段
		if !field.IsExported() {
			continue
		}

		// 获取字段名（优先使用 json tag，否则使用字段名）
		fieldName := getFieldName(field)

		// 创建参数信息
		paramInfo := &schema.ParameterInfo{
			Type: schema.DataType(paramTag.Type),
			Desc: paramTag.Description,
		}

		params[fieldName] = paramInfo

		// 如果是必需参数，添加到 required 列表
		if paramTag.Required {
			required = append(required, fieldName)
		}
	}

	return &schema.ToolInfo{
		Name:        toolTag.Name,
		Desc:        toolTag.Description,
		ParamsOneOf: schema.NewParamsOneOfByParams(params),
	}
}

// extractToolTag 提取工具标签
func extractToolTag(t reflect.Type) ToolTag {
	tag := ToolTag{}

	// 从结构体的 tag 中提取工具信息
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	// 由于 Go 的反射限制，我们无法直接从类型获取标签
	// 这里我们使用结构体名称作为默认值
	tag.Name = t.Name()
	tag.Description = "自动生成的工具"

	return tag
}

// extractParamTag 提取参数标签
func extractParamTag(field reflect.StructField) ParamTag {
	tag := ParamTag{}

	// 从字段的 tag 中提取参数信息
	if paramTag := field.Tag.Get("param"); paramTag != "" {
		// 解析 param tag，格式：type=value,desc=value,required=true
		parts := strings.Split(paramTag, ",")
		for _, part := range parts {
			kv := strings.Split(part, "=")
			if len(kv) == 2 {
				key := strings.TrimSpace(kv[0])
				value := strings.TrimSpace(kv[1])

				switch key {
				case "type":
					tag.Type = value
				case "desc":
					tag.Description = value
				case "required":
					tag.Required = value == "true"
				}
			}
		}
	}

	// 如果没有设置类型，根据 Go 类型推断
	if tag.Type == "" {
		tag.Type = getGoTypeToJSONType(field.Type)
	}

	// 如果没有设置描述，使用字段名
	if tag.Description == "" {
		tag.Description = field.Name
	}

	return tag
}

// getFieldName 获取字段名
func getFieldName(field reflect.StructField) string {
	// 优先使用 json tag
	if jsonTag := field.Tag.Get("json"); jsonTag != "" {
		// 解析 json tag，格式：fieldname,omitempty
		parts := strings.Split(jsonTag, ",")
		fieldName := parts[0]
		if fieldName != "" && fieldName != "-" {
			return fieldName
		}
	}

	// 否则使用字段名（转为小写）
	return strings.ToLower(field.Name)
}

// getGoTypeToJSONType 将 Go 类型转换为 JSON 类型
func getGoTypeToJSONType(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Bool:
		return "boolean"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return "integer"
	case reflect.Float32, reflect.Float64:
		return "number"
	case reflect.String:
		return "string"
	case reflect.Slice, reflect.Array:
		return "array"
	case reflect.Map, reflect.Struct:
		return "object"
	default:
		return "string"
	}
}

// CreateToolInfo 创建简单的 ToolInfo（保持向后兼容）
func CreateToolInfo(name, description string, params map[string]*schema.ParameterInfo) *schema.ToolInfo {
	return &schema.ToolInfo{
		Name:        name,
		Desc:        description,
		ParamsOneOf: schema.NewParamsOneOfByParams(params),
	}
}
