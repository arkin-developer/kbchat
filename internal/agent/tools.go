package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/arkin-developer/kbchat/pkg/utils"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

type Fragment struct {
	FileName    string `json:"file_name" param:"type=string,desc=文件名,required=true"`
	Content     string `json:"content" param:"type=string,desc=内容,required=true"`
	StartLine   int    `json:"start_line" param:"type=integer,desc=起始行数,required=true"`
	EndLine     int    `json:"end_line" param:"type=integer,desc=结束行数,required=true"`
	Description string `json:"description,omitempty" param:"type=string,desc=选择该片段的理由,required=false"`
}

// 搜索关键字相关行
func SearchKeywordFuncInfo() *schema.ToolInfo {
	return utils.CreateToolInfoFromStructWithName(SearchKeywordRequest{}, "search_keyword_tool", "搜索关键字相关行，关键字可以多个，中文用空格分隔，英文用逗号分隔")
}

// ListFileFuncInfo 包级函数，无需实例化即可获取工具信息
func ListFileFuncInfo() *schema.ToolInfo {
	return utils.CreateToolInfoFromStructWithName(ListFilesRequest{}, "list_files_tool", "列出资料文件夹中的所有文件")
}

// ReadFileContentFuncInfo 包级函数，无需实例化即可获取工具信息
func ReadFileContentFuncInfo() *schema.ToolInfo {
	return utils.CreateToolInfoFromStructWithName(ReadFileContentRequest{}, "read_file_content_tool", "读取文件内容，支持指定行数范围")
}

// StoreFragmentsFuncInfo 包级函数，无需实例化即可获取工具信息
func StoreFragmentsFuncInfo() *schema.ToolInfo {
	return utils.CreateToolInfoFromStructWithName(StoreFragmentsRequest{}, "store_fragments_tool", "存储所需片段")
}

// ===================== 列出文件工具定义 =====================
type ListFileFunc struct {
	Input  *ListFilesRequest
	Output *ListFilesResponse
}

type ListFilesRequest struct{}

type ListFilesResponse struct {
	Files []string `json:"files" param:"type=array,desc=文件列表,required=true"`
}

func (lf *ListFileFunc) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return ListFileFuncInfo(), nil
}

func (lf *ListFileFunc) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	if err := json.Unmarshal([]byte(argumentsInJSON), &lf.Input); err != nil {
		return "", errors.New("解析请求参数失败: " + err.Error())
	}
	uploadPath := config.App.UploadTempPath
	if uploadPath == "" {
		uploadPath = "./uploads"
	}
	// 列出上传文件夹中的所有文件
	files, err := os.ReadDir(uploadPath)
	if err != nil {
		return "", err
	}
	var fileNames []string
	for _, file := range files {
		if !file.IsDir() {
			fileNames = append(fileNames, file.Name())
		}
	}
	lf.Output = &ListFilesResponse{Files: fileNames}
	data, err := json.Marshal(lf.Output)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// ===================== 搜索关键字工具定义 =====================
type SearchKeywordFunc struct {
	Input  *SearchKeywordRequest
	Output *SearchKeywordResponse
}

type SearchKeywordRequest struct {
	Keyword  string `json:"keyword" param:"type=string,desc=关键词,required=true"`
	FileName string `json:"file_name" param:"type=string,desc=文件名,required=true"`
}

type SearchKeywordResponse struct {
	Fragments []Fragment `json:"fragments" param:"type=array,desc=片段列表,required=true"`
}

func (sk *SearchKeywordFunc) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return SearchKeywordFuncInfo(), nil
}

func (sk *SearchKeywordFunc) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	if err := json.Unmarshal([]byte(argumentsInJSON), &sk.Input); err != nil {
		return "", errors.New("解析请求参数失败: " + err.Error())
	}

	uploadPath := config.App.UploadTempPath
	if uploadPath == "" {
		uploadPath = "./uploads"
	}

	filePath := filepath.Join(uploadPath, sk.Input.FileName)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return "", fmt.Errorf("文件 %s 不存在", sk.Input.FileName)
	}

	content, err := readFileWithEncoding(filePath)
	if err != nil {
		return "", fmt.Errorf("无法读取文件: %v", err)
	}

	keywords := splitKeywords(sk.Input.Keyword)
	lines := strings.Split(content, "\n")

	var relevantLines []Fragment
	for i, line := range lines {
		if containsKeywords(line, keywords) {
			relevantLines = append(relevantLines, Fragment{
				FileName:  sk.Input.FileName,
				Content:   strings.TrimSpace(line),
				StartLine: i + 1,
				EndLine:   i + 1,
			})
		}
	}

	if len(relevantLines) > 30 {
		relevantLines = smartSampleLines(relevantLines, 30)
	}

	fragments := relevantLines

	sk.Output = &SearchKeywordResponse{Fragments: fragments}
	data, err := json.Marshal(sk.Output)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func splitKeywords(keywordStr string) []string {
	if keywordStr == "" {
		return []string{}
	}

	hasChinese := regexp.MustCompile(`\p{Han}`).MatchString(keywordStr)

	var keywords []string
	if hasChinese {
		keywords = regexp.MustCompile(`[,\s]+`).Split(keywordStr, -1)
	} else {
		if strings.Contains(keywordStr, ",") {
			keywords = strings.Split(keywordStr, ",")
		} else {
			keywords = regexp.MustCompile(`\s+`).Split(keywordStr, -1)
		}
	}

	var result []string
	for _, k := range keywords {
		k = strings.TrimSpace(k)
		if k != "" {
			result = append(result, k)
		}
	}
	return result
}

func containsKeywords(line string, keywords []string) bool {
	lineLower := strings.ToLower(line)
	for _, keyword := range keywords {
		if strings.Contains(lineLower, strings.ToLower(keyword)) {
			return true
		}
	}
	return false
}

func smartSampleLines(relevantLines []Fragment, limit int) []Fragment {
	if len(relevantLines) <= limit {
		return relevantLines
	}

	sortedLines := make([]Fragment, len(relevantLines))
	copy(sortedLines, relevantLines)
	sort.Slice(sortedLines, func(i, j int) bool {
		return sortedLines[i].StartLine < sortedLines[j].StartLine
	})

	type scoredLine struct {
		fragment Fragment
		score    float64
	}

	var scored []scoredLine
	for _, line := range sortedLines {
		content := strings.ToLower(line.Content)
		keywordCount := 0
		for _, kw := range []string{"bonus action", "spellcasting", "cantrip", "casting time", "same turn"} {
			if strings.Contains(content, kw) {
				keywordCount++
			}
		}
		contentLength := float64(len(content))
		score := float64(keywordCount)*10 + (contentLength / 10)
		if score > 5 {
			score = 5
		}
		scored = append(scored, scoredLine{fragment: line, score: score})
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})

	sampled := make([]Fragment, 0, limit)
	for i := 0; i < limit && i < len(scored); i++ {
		sampled = append(sampled, scored[i].fragment)
	}

	return sampled
}

func readFileWithEncoding(filePath string) (string, error) {
	encodings := []string{"utf-8", "gbk", "gb2312", "latin-1"}

	for _, encoding := range encodings {
		data, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}

		if encoding == "utf-8" {
			if utf8.Valid(data) {
				return string(data), nil
			}
		}
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// ============================  读取文件内容工具定义 =====================
type ReadFileContentFunc struct {
	Input  *ReadFileContentRequest
	Output *ReadFileContentResponse
}

type ReadFileContentRequest struct {
	FilePath  string `json:"file_path" param:"type=string,desc=文件路径,required=true"`
	StartLine int    `json:"start_line" param:"type=integer,desc=起始行数,required=false"`
	EndLine   int    `json:"end_line" param:"type=integer,desc=结束行数,required=false"`
}

type ReadFileContentResponse struct {
	Fragment Fragment `json:"fragment" param:"type=object,desc=片段,required=true"`
}

func (rfc *ReadFileContentFunc) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return ReadFileContentFuncInfo(), nil
}

func (rfc *ReadFileContentFunc) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	if err := json.Unmarshal([]byte(argumentsInJSON), &rfc.Input); err != nil {
		return "", errors.New("解析请求参数失败: " + err.Error())
	}

	filePath := rfc.Input.FilePath
	if filePath == "" {
		return "", errors.New("文件路径不能为空")
	}

	// 如果不是绝对路径，则基于 upload 目录构建完整路径
	if !filepath.IsAbs(filePath) {
		uploadPath := config.App.UploadTempPath
		if uploadPath == "" {
			uploadPath = "./uploads"
		}
		filePath = filepath.Join(uploadPath, filePath)
	}

	content, err := readFileWithEncoding(filePath)
	if err != nil {
		return "", fmt.Errorf("无法读取文件: %v", err)
	}

	lines := strings.Split(content, "\n")
	startLine := rfc.Input.StartLine
	endLine := rfc.Input.EndLine

	if startLine <= 0 {
		startLine = 1
	}

	if endLine <= 0 {
		endLine = len(lines)
	}

	if startLine > endLine {
		return "", errors.New("起始行数不能大于结束行数")
	}

	fragment := Fragment{
		FileName:  filepath.Base(filePath),
		Content:   strings.Join(lines[startLine-1:endLine], "\n"),
		StartLine: startLine,
		EndLine:   endLine,
	}
	rfc.Output = &ReadFileContentResponse{Fragment: fragment}
	data, err := json.Marshal(rfc.Output)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// ===================== 存储所需片段工具定义 =====================
type StoreFragmentsFunc struct {
	Input     *StoreFragmentsRequest
	Output    *StoreFragmentsResponse
	Fragments []Fragment
}

type FragmentMetadata struct {
	FileName    string `json:"file_name" param:"type=string,desc=文件名,required=true"`
	StartLine   int    `json:"start_line" param:"type=integer,desc=起始行数,required=true"`
	EndLine     int    `json:"end_line" param:"type=integer,desc=结束行数,required=true"`
	Description string `json:"description,omitempty" param:"type=string,desc=选择该片段的理由,required=false"`
}

type StoreFragmentsRequest struct {
	Fragments []FragmentMetadata `json:"fragments" param:"type=array,desc=片段列表,required=true"`
}

type StoreFragmentsResponse struct {
	Message string `json:"message" param:"type=string,desc=消息,required=true"`
}

func (sf *StoreFragmentsFunc) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return StoreFragmentsFuncInfo(), nil

}

func (sf *StoreFragmentsFunc) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	if err := json.Unmarshal([]byte(argumentsInJSON), &sf.Input); err != nil {
		return "", errors.New("解析请求参数失败: " + err.Error())
	}
	for _, fragment := range sf.Input.Fragments {
		filePath := filepath.Join(config.App.UploadTempPath, fragment.FileName)
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			return "", fmt.Errorf("文件 %s 不存在", fragment.FileName)
		}
		content, err := readFileWithEncoding(filePath)
		if err != nil {
			return "", fmt.Errorf("无法读取文件: %v", err)
		}
		lines := strings.Split(content, "\n")
		startLine := fragment.StartLine
		endLine := fragment.EndLine
		if startLine <= 0 {
			startLine = 1
		}
		if endLine <= 0 {
			endLine = len(lines)
		}
		if startLine > endLine {
			return "", errors.New("起始行数不能大于结束行数")
		}
		sf.Fragments = append(sf.Fragments, Fragment{
			FileName:    fragment.FileName,
			Content:     strings.Join(lines[startLine-1:endLine], "\n"),
			StartLine:   startLine,
			EndLine:     endLine,
			Description: fragment.Description,
		})
	}
	sf.Output = &StoreFragmentsResponse{Message: ""}
	data, err := json.Marshal(sf.Output)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// 类型检查
var _ tool.InvokableTool = (*ListFileFunc)(nil)
var _ tool.InvokableTool = (*SearchKeywordFunc)(nil)
var _ tool.InvokableTool = (*ReadFileContentFunc)(nil)
var _ tool.InvokableTool = (*StoreFragmentsFunc)(nil)
