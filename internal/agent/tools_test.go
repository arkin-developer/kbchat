package agent

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/cloudwego/eino/components/tool"
)

// 测试命令：go test -v -run TestListFileFunc ./internal/agent/
func TestListFileFunc(t *testing.T) {
	lf := &ListFileFunc{}

	// 测试 Info 方法
	info, err := lf.Info(context.Background())
	if err != nil {
		t.Fatalf("获取工具信息失败: %v", err)
	}
	t.Logf("工具名称: %s", info.Name)
	t.Logf("工具描述: %s", info.Desc)

	// 使用真实的 upload 目录
	testDir := config.App.UploadTempPath
	if testDir == "" {
		testDir = "/Users/arkin/Desktop/Dev/kbchat/upload"
	}

	// 更新配置以使用真实目录
	config.App.UploadTempPath = testDir

	// 确保目录存在
	if err := os.MkdirAll(testDir, 0755); err != nil {
		t.Fatalf("创建测试目录失败: %v", err)
	}

	// 读取真实目录中的文件（不创建测试文件）
	realFiles, err := os.ReadDir(testDir)
	if err != nil {
		t.Logf("读取目录失败: %v，将使用默认测试", err)
	}
	t.Logf("真实目录 %s 中有 %d 个文件", testDir, len(realFiles))

	// 测试 InvokableRun 方法
	args, _ := json.Marshal(&ListFilesRequest{})
	result, err := lf.InvokableRun(context.Background(), string(args))
	t.Logf("result: %s", result)
	if err != nil {
		t.Fatalf("执行工具失败: %v", err)
	}

	var response ListFilesResponse
	if err := json.Unmarshal([]byte(result), &response); err != nil {
		t.Fatalf("解析结果失败: %v", err)
	}

	if len(response.Files) == 0 {
		t.Error("未找到任何文件")
	}

	t.Logf("找到 %d 个文件: %v", len(response.Files), response.Files)

	if len(response.Files) == 0 {
		t.Log("警告: upload 目录中没有文件，请先添加一些文件进行测试")
	}
}

// 测试命令：go test -run TestSearchKeywordFunc ./pkg/agent/
func TestSearchKeywordFunc(t *testing.T) {
	sk := &SearchKeywordFunc{}

	// 测试 Info 方法
	info, err := sk.Info(context.Background())
	if err != nil {
		t.Fatalf("获取工具信息失败: %v", err)
	}
	t.Logf("工具名称: %s", info.Name)
	t.Logf("工具描述: %s", info.Desc)

	// 使用真实的文件
	testDir := config.App.UploadTempPath
	if testDir == "" {
		testDir = "/Users/arkin/Desktop/Dev/kbchat/upload"
	}

	// 更新配置以使用真实目录
	config.App.UploadTempPath = testDir

	// 使用真实文件名
	testFile := "凡人修仙传test.txt"

	// 测试搜索关键词
	request := &SearchKeywordRequest{
		Keyword:  "韩立 七玄门",
		FileName: testFile,
	}
	args, _ := json.Marshal(request)

	result, err := sk.InvokableRun(context.Background(), string(args))
	if err != nil {
		t.Fatalf("执行工具失败: %v", err)
	}

	var response SearchKeywordResponse
	if err := json.Unmarshal([]byte(result), &response); err != nil {
		t.Fatalf("解析结果失败: %v", err)
	}

	if len(response.Fragments) == 0 {
		t.Error("未找到匹配的片段")
	}

	t.Logf("找到 %d 个匹配片段:", len(response.Fragments))
	for i, fragment := range response.Fragments {
		t.Logf("片段 %d: 第%d-%d行: %s", i+1, fragment.StartLine, fragment.EndLine, fragment.Content)
	}
}

// 测试命令：go test -run TestReadFileContentFunc ./pkg/agent/
func TestReadFileContentFunc(t *testing.T) {
	rfc := &ReadFileContentFunc{}

	// 测试 Info 方法
	info, err := rfc.Info(context.Background())
	if err != nil {
		t.Fatalf("获取工具信息失败: %v", err)
	}
	t.Logf("工具名称: %s", info.Name)
	t.Logf("工具描述: %s", info.Desc)

	// 使用真实的文件
	testDir := config.App.UploadTempPath
	if testDir == "" {
		testDir = "/Users/arkin/Desktop/Dev/kbchat/upload"
	}

	// 使用真实文件路径
	filePath := filepath.Join(testDir, "凡人修仙传test.txt")

	// 测试读取文件内容（读取第20-30行，包含韩立相关信息）
	request := &ReadFileContentRequest{
		FilePath:  filePath,
		StartLine: 20,
		EndLine:   30,
	}
	args, _ := json.Marshal(request)

	result, err := rfc.InvokableRun(context.Background(), string(args))
	if err != nil {
		t.Fatalf("执行工具失败: %v", err)
	}

	var response ReadFileContentResponse
	if err := json.Unmarshal([]byte(result), &response); err != nil {
		t.Fatalf("解析结果失败: %v", err)
	}

	if response.Fragment.StartLine != 20 || response.Fragment.EndLine != 30 {
		t.Errorf("行号不正确: 期望 20-30, 实际 %d-%d", response.Fragment.StartLine, response.Fragment.EndLine)
	}

	t.Logf("读取第%d-%d行内容:\n%s", response.Fragment.StartLine, response.Fragment.EndLine, response.Fragment.Content)
}

// 测试命令：go test -run TestToolsInterface ./pkg/agent/
func TestToolsInterface(t *testing.T) {
	tools := []tool.BaseTool{
		&ListFileFunc{},
		&SearchKeywordFunc{},
		&ReadFileContentFunc{},
	}

	for _, tool := range tools {
		info, err := tool.Info(context.Background())
		if err != nil {
			t.Errorf("工具获取信息失败: %v", err)
			continue
		}
		t.Logf("工具名称: %s, 描述: %s", info.Name, info.Desc)
	}
}

// 测试命令：go test -v -run TestStoreFragmentsFunc ./internal/agent/
func TestStoreFragmentsFunc(t *testing.T) {
	sf := &StoreFragmentsFunc{}

	// 使用临时目录，避免在仓库中生成本地文件
	dir := t.TempDir()
	// 确保工具读取的基准路径与我们一致
	config.App.UploadTempPath = dir

	// 在临时上传目录创建测试文件
	fileName := "store_frag_test.txt"
	filePath := filepath.Join(dir, fileName)
	content := "line1\nline2\nline3\nline4\nline5\n"
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		t.Fatalf("写入测试文件失败: %v", err)
	}

	// 组装请求：读取第2-4行
	req := &StoreFragmentsRequest{
		Fragments: []FragmentMetadata{{
			FileName:  fileName,
			StartLine: 2,
			EndLine:   4,
		}},
	}
	args, _ := json.Marshal(req)

	// 执行
	out, err := sf.InvokableRun(context.Background(), string(args))
	if err != nil {
		t.Fatalf("执行 StoreFragmentsFunc 失败: %v", err)
	}
	t.Logf("返回: %s", out)

	// 校验内部收集到的片段
	if len(sf.Fragments) != 1 {
		t.Fatalf("期望 1 个片段，实际 %d", len(sf.Fragments))
	}
	frag := sf.Fragments[0]
	if frag.FileName != fileName {
		t.Errorf("文件名不匹配: %s", frag.FileName)
	}
	if frag.StartLine != 2 || frag.EndLine != 4 {
		t.Errorf("行号不匹配: %d-%d", frag.StartLine, frag.EndLine)
	}
	want := "line2\nline3\nline4"
	if frag.Content != want {
		t.Errorf("内容不匹配:\nwant=%q\n got=%q", want, frag.Content)
	}
}
