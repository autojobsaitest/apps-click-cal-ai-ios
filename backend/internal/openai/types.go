package openai

// --- OpenAI API request types ---

type ChatCompletionRequest struct {
	Model          string         `json:"model"`
	ResponseFormat ResponseFormat `json:"response_format"`
	Messages       []Message      `json:"messages"`
	MaxTokens      int            `json:"max_tokens"`
}

type ResponseFormat struct {
	Type string `json:"type"`
}

type Message struct {
	Role    string      `json:"role"`
	Content interface{} `json:"content"` // string for system, []ContentPart for user
}

type ContentPart struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *ImageURL `json:"image_url,omitempty"`
}

type ImageURL struct {
	URL    string `json:"url"`
	Detail string `json:"detail"`
}

// --- OpenAI API response types ---

type ChatCompletionResponse struct {
	Choices []Choice `json:"choices"`
}

type Choice struct {
	Message ResponseMessage `json:"message"`
}

type ResponseMessage struct {
	Content string `json:"content"`
}

type OpenAIErrorResponse struct {
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

// --- Food analysis result (returned to iOS client) ---

type FoodAnalysisResult struct {
	DishName       string   `json:"dish_name"`
	Confidence     float64  `json:"confidence"`
	Calories       float64  `json:"calories"`
	ProteinG       float64  `json:"protein_g"`
	CarbsG         float64  `json:"carbs_g"`
	FatG           float64  `json:"fat_g"`
	FiberG         float64  `json:"fiber_g"`
	Ingredients    []string `json:"ingredients"`
	PortionWeightG float64  `json:"portion_weight_g"`
	Notes          string   `json:"notes"`
}
