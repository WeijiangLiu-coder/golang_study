package model

type SaveOrCreateReq struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	UserID  uint   `json:"user_id"`
}
type SaveOrCreateResp struct {
	Message string
}

type ListAllReq struct {
	PageIndex int `json:"page_index"`
	PageSize  int `json:"page_size"`
}
type ListAllResp struct {
	Posts     []PostResponse `json:"posts"`
	Total     int64          `json:"total"`
	PageIndex int            `json:"page_index"`
	PageSize  int            `json:"page_size"`
}
type GetAllUserPostReq struct {
	PageIndex int `json:"page_index"`
	PageSize  int `json:"page_size"`
}
type GetAllUserPostResp struct {
	Posts     []PostResponse `json:"posts"`
	Total     int64          `json:"total"`
	PageIndex int            `json:"page_index"`
	PageSize  int            `json:"page_size"`
}

type DeletePostReq struct {
	PostID uint `json:"post_id"`
}
type DeletePostResp struct {
	Message string
}
