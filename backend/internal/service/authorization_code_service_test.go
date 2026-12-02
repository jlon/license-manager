package service

import (
	"context"
	"testing"
	"time"

	"license-manager/internal/models"
	"license-manager/internal/repository"

	"github.com/gin-gonic/gin"
)

// fakeAuthorizationCodeRepo 只实现续期路径用到的仓储方法，其余留空。
type fakeAuthorizationCodeRepo struct {
	stored  *models.AuthorizationCode
	updated *models.AuthorizationCode
}

func (f *fakeAuthorizationCodeRepo) CreateAuthorizationCode(context.Context, *models.AuthorizationCode) error {
	return nil
}

func (f *fakeAuthorizationCodeRepo) GetAuthorizationCodeByID(context.Context, string) (*models.AuthorizationCode, error) {
	if f.stored == nil {
		return nil, repository.ErrAuthorizationCodeNotFound
	}
	return f.stored, nil
}

func (f *fakeAuthorizationCodeRepo) GetAuthorizationCodeList(context.Context, *models.AuthorizationCodeListRequest) (*models.AuthorizationCodeListResponse, error) {
	return nil, nil
}

func (f *fakeAuthorizationCodeRepo) UpdateAuthorizationCode(_ context.Context, authCode *models.AuthorizationCode) error {
	f.updated = authCode
	return nil
}

func (f *fakeAuthorizationCodeRepo) DeleteAuthorizationCode(context.Context, string) error { return nil }

func (f *fakeAuthorizationCodeRepo) CheckCustomerExists(context.Context, string) (bool, error) {
	return true, nil
}

func (f *fakeAuthorizationCodeRepo) GetAuthorizationChangeList(context.Context, string, *models.AuthorizationChangeListRequest) (*models.AuthorizationChangeListResponse, error) {
	return nil, nil
}

func (f *fakeAuthorizationCodeRepo) RecordAuthorizationChange(context.Context, *models.AuthorizationChange) error {
	return nil
}

func renewalRequest(start, end, changeType string) *models.AuthorizationCodeUpdateRequest {
	reason := "test"
	return &models.AuthorizationCodeUpdateRequest{
		StartDate:  &start,
		EndDate:    &end,
		ChangeType: changeType,
		Reason:     &reason,
	}
}

func dayLayout(t time.Time) string { return t.Format("2006-01-02") }

// 服务从 gin.Context 读取操作人；直接构造一个带 user_id 的实例即可。
func adminContext() *gin.Context {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(nil)
	c.Set("user_id", "user-1")
	return c
}

// 续期把起始日选到了未来（期限面板只允许选今天之后），不能让授权窗口坍缩成未来的一天：
// 已生效的授权码必须保留原起始日，否则客户端会以 "signed license is not yet valid" 拒绝整份授权。
func TestUpdateAuthorizationCodeRenewalKeepsExistingStartDate(t *testing.T) {
	now := time.Now()
	originalStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local).AddDate(0, 0, -30)
	originalEnd := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, time.Local).AddDate(0, 0, 30)
	id := "auth-1"
	fake := &fakeAuthorizationCodeRepo{stored: &models.AuthorizationCode{
		ID:        id,
		StartDate: originalStart,
		EndDate:   originalEnd,
	}}
	svc := &authorizationCodeService{authCodeRepo: fake}
	ctx := adminContext()

	target := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local).AddDate(0, 8, 0)
	got, err := svc.UpdateAuthorizationCode(ctx, id, renewalRequest(dayLayout(target), dayLayout(target), "renewal"))
	if err != nil {
		t.Fatalf("续期失败: %v", err)
	}
	if !got.StartDate.Equal(originalStart) {
		t.Fatalf("起始日被改到 %s，应保持 %s", got.StartDate, originalStart)
	}
	if !got.StartDate.Before(got.EndDate) {
		t.Fatalf("授权窗口非法: %s ~ %s", got.StartDate, got.EndDate)
	}
	if got.EndDate.Before(now) {
		t.Fatalf("续期后有效期仍在过去: %s", got.EndDate)
	}
}

// 已生效的授权码不允许把结束日改到过去（那等于立即作废）。
func TestUpdateAuthorizationCodeRejectsPastEndDateOnActiveCode(t *testing.T) {
	now := time.Now()
	originalStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local).AddDate(0, 0, -10)
	fake := &fakeAuthorizationCodeRepo{stored: &models.AuthorizationCode{
		ID:        "auth-2",
		StartDate: originalStart,
		EndDate:   originalStart.AddDate(0, 0, 60),
	}}
	svc := &authorizationCodeService{authCodeRepo: fake}
	ctx := adminContext()

	past := originalStart.AddDate(0, 0, -1)
	if _, err := svc.UpdateAuthorizationCode(ctx, "auth-2", renewalRequest(dayLayout(past), dayLayout(past), "renewal")); err == nil {
		t.Fatal("结束日在过去时应当报错")
	}
	if fake.updated != nil {
		t.Fatal("校验失败时不应写库")
	}
}

// 尚未生效的授权码仍可预约未来起始日。
func TestUpdateAuthorizationCodeAllowsFutureStartForUnstartedCode(t *testing.T) {
	now := time.Now()
	futureStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local).AddDate(0, 1, 0)
	futureEnd := futureStart.AddDate(0, 10, 0)
	fake := &fakeAuthorizationCodeRepo{stored: &models.AuthorizationCode{
		ID:        "auth-3",
		StartDate: futureStart,
		EndDate:   futureEnd,
	}}
	svc := &authorizationCodeService{authCodeRepo: fake}
	ctx := adminContext()

	later := futureStart.AddDate(0, 1, 0)
	got, err := svc.UpdateAuthorizationCode(ctx, "auth-3", renewalRequest(dayLayout(later), dayLayout(futureEnd.AddDate(0, 1, 0)), "renewal"))
	if err != nil {
		t.Fatalf("预约未来起始日应当允许: %v", err)
	}
	if !got.StartDate.Equal(later) {
		t.Fatalf("起始日应为 %s，实际 %s", later, got.StartDate)
	}
}
