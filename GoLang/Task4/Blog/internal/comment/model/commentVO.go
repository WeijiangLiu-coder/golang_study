package model

type PostCommentReq struct {
	Content string `json:"content"`
	UserID  uint   `json:"user_id"`
	PostID  uint   `json:"post_id"`
}
type PostCommentResp struct {
	Message string `json:"message"`
}
type FindByPostIdReq struct {
	PostID uint `json:"post_id"`
}
type FindByPostIdResp struct {
	Comments []CommentResp
}
type CommentResp struct {
	Content string `json:"content"`
	UserID  uint   `json:"user_id"`
}
