package services

import (
	"bytes"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ProductClient pay-unify-backend 商品服务客户端
type ProductClient struct {
	BaseURL   string       // pay-unify-backend API地址
	AppID     string       // 应用ID
	AppSecret string       // 应用密钥
	Client    *http.Client // HTTP客户端
}

// ProductClientConfig 客户端配置
type ProductClientConfig struct {
	BaseURL   string
	AppID     string
	AppSecret string
	Timeout   int // 超时时间（秒）
}

// NewProductClient 创建商品服务客户端
func NewProductClient(config *ProductClientConfig) *ProductClient {
	if config == nil {
		return nil
	}

	if config.Timeout <= 0 {
		config.Timeout = 30
	}

	return &ProductClient{
		BaseURL:   strings.TrimRight(config.BaseURL, "/"),
		AppID:     config.AppID,
		AppSecret: config.AppSecret,
		Client: &http.Client{
			Timeout: time.Duration(config.Timeout) * time.Second,
		},
	}
}

// Product 商品信息
type Product struct {
	ID            uint      `json:"id"`
	ProjectID     string    `json:"projectId"`
	ProductID     string    `json:"productId"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Type          string    `json:"type"` // coin/vip/combo
	Price         float64   `json:"price"`
	OriginalPrice float64   `json:"originalPrice"`
	CoinAmount    int       `json:"coinAmount"`
	BonusCoin     int       `json:"bonusCoin"`
	VipDays       int       `json:"vipDays"`
	Icon          string    `json:"icon"`
	Sort          int       `json:"sort"`
	Status        string    `json:"status"` // active/inactive
	Sales         int64     `json:"sales"`  // 销量
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

// ProductListRequest 商品列表请求参数
type ProductListRequest struct {
	ProjectID string `json:"projectId,omitempty"` // 项目ID
	Type      string `json:"type,omitempty"`      // 商品类型
	Status    string `json:"status,omitempty"`    // 状态
	Page      int    `json:"page,omitempty"`      // 页码
	PageSize  int    `json:"pageSize,omitempty"`  // 每页数量
}

// ProductListResponse 商品列表响应
type ProductListResponse struct {
	List     []Product `json:"list"`
	Total    int64     `json:"total"`
	Page     int       `json:"page"`
	PageSize int       `json:"pageSize"`
}

// CreateProductRequest 创建商品请求
type CreateProductRequest struct {
	ProjectID     string  `json:"projectId"`
	ProductID     string  `json:"productId"`
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	Type          string  `json:"type"`
	Price         float64 `json:"price"`
	OriginalPrice float64 `json:"originalPrice,omitempty"`
	CoinAmount    int     `json:"coinAmount,omitempty"`
	BonusCoin     int     `json:"bonusCoin,omitempty"`
	VipDays       int     `json:"vipDays,omitempty"`
	Icon          string  `json:"icon,omitempty"`
	Sort          int     `json:"sort,omitempty"`
}

// UpdateProductRequest 更新商品请求
type UpdateProductRequest struct {
	ProjectID     string  `json:"projectId,omitempty"`
	Name          string  `json:"name,omitempty"`
	Description   string  `json:"description,omitempty"`
	Price         float64 `json:"price,omitempty"`
	OriginalPrice float64 `json:"originalPrice,omitempty"`
	CoinAmount    int     `json:"coinAmount,omitempty"`
	BonusCoin     int     `json:"bonusCoin,omitempty"`
	VipDays       int     `json:"vipDays,omitempty"`
	Icon          string  `json:"icon,omitempty"`
	Sort          int     `json:"sort,omitempty"`
	Status        string  `json:"status,omitempty"`
}

// APIResponse 统一的API响应结构
type APIResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// ProjectIdItem 项目ID信息
type ProjectIdItem struct {
	ProjectId string `json:"projectId"` // 项目ID
	Count     int64  `json:"count"`     // 商品数量
}

// generateSign 生成签名
// 签名算法：
// 1. 将所有参数（包括 app_id, timestamp, nonce）按 key 排序
// 2. 拼接成 key1=value1&key2=value2 格式
// 3. 在末尾拼接 &key=app_secret
// 4. 对整个字符串进行 MD5 加密，转大写
func (c *ProductClient) generateSign(params map[string]string) string {
	// 添加公共参数
	params["app_id"] = c.AppID

	// 按 key 排序
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// 拼接字符串
	var signStr strings.Builder
	for i, k := range keys {
		if i > 0 {
			signStr.WriteString("&")
		}
		signStr.WriteString(k)
		signStr.WriteString("=")
		signStr.WriteString(params[k])
	}

	// 添加密钥
	signStr.WriteString("&key=")
	signStr.WriteString(c.AppSecret)

	// MD5 加密并转大写
	hash := md5.Sum([]byte(signStr.String()))
	return strings.ToUpper(fmt.Sprintf("%x", hash))
}

// doRequest 执行HTTP请求
func (c *ProductClient) doRequest(method, path string, queryParams map[string]string, body interface{}) (*APIResponse, error) {
	// 构建URL
	url := c.BaseURL + path

	// 生成签名参数
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	nonce := fmt.Sprintf("%d", time.Now().UnixNano())

	signParams := make(map[string]string)
	if queryParams != nil {
		for k, v := range queryParams {
			signParams[k] = v
		}
	}
	signParams["timestamp"] = timestamp
	signParams["nonce"] = nonce

	// 生成签名
	sign := c.generateSign(signParams)

	// 构建请求体
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("序列化请求体失败: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	// 创建请求
	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-App-Id", c.AppID)
	req.Header.Set("X-Timestamp", timestamp)
	req.Header.Set("X-Nonce", nonce)
	req.Header.Set("X-Sign", sign)

	// 添加查询参数
	if queryParams != nil {
		q := req.URL.Query()
		for k, v := range queryParams {
			q.Add(k, v)
		}
		req.URL.RawQuery = q.Encode()
	}

	// 执行请求
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("执行请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应体
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	// 解析响应
	var apiResp APIResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w, 响应内容: %s", err, string(respBody))
	}

	// 检查业务状态码
	if apiResp.Code != 200 {
		return &apiResp, fmt.Errorf("API返回错误: %s (code: %d)", apiResp.Message, apiResp.Code)
	}

	return &apiResp, nil
}

// GetProducts 获取商品列表
func (c *ProductClient) GetProducts(req *ProductListRequest) (*ProductListResponse, error) {
	queryParams := make(map[string]string)
	if req.ProjectID != "" {
		queryParams["projectId"] = req.ProjectID
	}
	if req.Type != "" {
		queryParams["type"] = req.Type
	}
	if req.Status != "" {
		queryParams["status"] = req.Status
	}
	if req.Page > 0 {
		queryParams["page"] = strconv.Itoa(req.Page)
	}
	if req.PageSize > 0 {
		queryParams["pageSize"] = strconv.Itoa(req.PageSize)
	}

	resp, err := c.doRequest("GET", "/api/v1/products", queryParams, nil)
	if err != nil {
		return nil, err
	}

	var result ProductListResponse
	if err := json.Unmarshal(resp.Data, &result); err != nil {
		return nil, fmt.Errorf("解析商品列表失败: %w", err)
	}

	return &result, nil
}

// GetProduct 获取商品详情
func (c *ProductClient) GetProduct(productID string) (*Product, error) {
	path := fmt.Sprintf("/api/v1/products/%s", productID)
	resp, err := c.doRequest("GET", path, nil, nil)
	if err != nil {
		return nil, err
	}

	var product Product
	if err := json.Unmarshal(resp.Data, &product); err != nil {
		return nil, fmt.Errorf("解析商品详情失败: %w", err)
	}

	return &product, nil
}

// GetProjectIds 获取所有项目ID列表
func (c *ProductClient) GetProjectIds() ([]ProjectIdItem, error) {
	// 构建请求
	req, err := http.NewRequest("GET", c.BaseURL+"/api/v1/products/project-ids", nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	// 发送请求
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	// 解析响应
	var response struct {
		Code    int             `json:"code"`
		Message string          `json:"message"`
		Data    []ProjectIdItem `json:"data"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if response.Code != 200 {
		return nil, fmt.Errorf("API 错误: %s", response.Message)
	}

	return response.Data, nil
}

// CreateProduct 创建商品
func (c *ProductClient) CreateProduct(req *CreateProductRequest) (*Product, error) {
	resp, err := c.doRequest("POST", "/api/v1/products", nil, req)
	if err != nil {
		return nil, err
	}

	var product Product
	if err := json.Unmarshal(resp.Data, &product); err != nil {
		return nil, fmt.Errorf("解析创建结果失败: %w", err)
	}

	return &product, nil
}

// UpdateProduct 更新商品
func (c *ProductClient) UpdateProduct(productID string, req *UpdateProductRequest) error {
	path := fmt.Sprintf("/api/v1/products/%s", productID)
	_, err := c.doRequest("PUT", path, nil, req)
	return err
}

// DeleteProduct 删除商品
func (c *ProductClient) DeleteProduct(productID string) error {
	path := fmt.Sprintf("/api/v1/products/%s", productID)
	_, err := c.doRequest("DELETE", path, nil, nil)
	return err
}

// UpdateProductStatus 更新商品状态
func (c *ProductClient) UpdateProductStatus(productID, status string) error {
	path := fmt.Sprintf("/api/v1/products/%s/status", productID)
	queryParams := map[string]string{
		"status": status,
	}
	_, err := c.doRequest("PUT", path, queryParams, nil)
	return err
}
