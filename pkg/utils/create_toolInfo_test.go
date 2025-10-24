package utils

import (
	"testing"
)

// 测试结构体 - 使用自定义标签
type TestUserCompanyRequest struct {
	Name  string `json:"name" param:"type=string,desc=用户的姓名,required=true"`
	Email string `json:"email" param:"type=string,desc=用户的邮箱,required=true"`
}

// 测试结构体 - 使用默认推断
type TestUserSalaryRequest struct {
	Name  string `json:"name" param:"desc=用户的姓名,required=true"`
	Email string `json:"email" param:"desc=用户的邮箱,required=true"`
}

// 测试结构体 - 最小配置
type SimpleRequest struct {
	Query string `json:"query"`
}

type FinishedState struct {
	Finished bool   `json:"finished" param:"type=boolean,desc=回答是否完成,required=true"`
	Reason   string `json:"reason" param:"type=string,desc=判断完成或未完成任务的原因,required=true"`
}

// 测试命令：go test -v -run TestCreateToolInfoFromStruct ./pkg/utils/
func TestCreateToolInfoFromStruct(t *testing.T) {
	t.Run("完整标签配置", func(t *testing.T) {
		req := TestUserCompanyRequest{}
		toolInfo := CreateToolInfoFromStructWithName(req, "user_company", "根据用户的姓名和邮箱，查询用户的公司和职位信息")

		if toolInfo.Name != "user_company" {
			t.Errorf("期望工具名称为 user_company，实际为 %s", toolInfo.Name)
		}

		if toolInfo.Desc != "根据用户的姓名和邮箱，查询用户的公司和职位信息" {
			t.Errorf("期望描述不匹配，实际为 %s", toolInfo.Desc)
		}

		// 检查参数
		if toolInfo.ParamsOneOf == nil {
			t.Error("ParamsOneOf 不应为 nil")
		}
	})

	t.Run("默认类型推断", func(t *testing.T) {
		req := TestUserSalaryRequest{}
		toolInfo := CreateToolInfoFromStructWithName(req, "user_salary", "根据用户的姓名和邮箱，查询用户的薪酬信息")

		if toolInfo.Name != "user_salary" {
			t.Errorf("期望工具名称为 user_salary，实际为 %s", toolInfo.Name)
		}
	})

	t.Run("最小配置", func(t *testing.T) {
		req := SimpleRequest{}
		toolInfo := CreateToolInfoFromStruct(req)

		if toolInfo.Name != "SimpleRequest" {
			t.Errorf("期望工具名称为 SimpleRequest，实际为 %s", toolInfo.Name)
		}
	})

	t.Run("FinishedState", func(t *testing.T) {
		req := FinishedState{}
		toolInfo := CreateToolInfoFromStructWithName(req, "finished_state", "判断回答是否完成")

		t.Logf("toolInfo: %+v", toolInfo)
	})
}
