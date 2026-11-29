package job

type CreateMinigameServer struct {
	ServerID string `json:"server_id"`
	JobID    string `json:"job_id,omitempty"`
}

func (CreateMinigameServer) Kind() string {
	return "create_minigame_server"
}

type DeleteMinigameServer struct {
	ServerID string `json:"server_id"`
	JobID    string `json:"job_id,omitempty"`
}

func (DeleteMinigameServer) Kind() string {
	return "delete_minigame_server"
}

type PushImage struct {
	ImageID string `json:"image_id"`
}

func (PushImage) Kind() string {
	return "push_image"
}
