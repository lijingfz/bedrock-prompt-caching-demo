package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
)

const (
	modelID = "us.anthropic.claude-sonnet-4-20250514-v1:0"
	region  = "us-east-1"
)

type Message struct {
	Role    string        `json:"role"`
	Content []ContentBlock `json:"content"`
}

type ContentBlock struct {
	Type      string     `json:"type"`
	Text      string     `json:"text,omitempty"`
	CacheControl *CacheControl `json:"cache_control,omitempty"`
}

type CacheControl struct {
	Type string `json:"type"`
}

type Request struct {
	AnthropicVersion string    `json:"anthropic_version"`
	MaxTokens        int       `json:"max_tokens"`
	System           []ContentBlock `json:"system,omitempty"`
	Messages         []Message `json:"messages"`
}

type Response struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Role    string `json:"role"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Usage struct {
		InputTokens              int `json:"input_tokens"`
		CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
		CacheReadInputTokens     int `json:"cache_read_input_tokens"`
		OutputTokens             int `json:"output_tokens"`
	} `json:"usage"`
}

func main() {
	ctx := context.Background()

	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	client := bedrockruntime.NewFromConfig(cfg)

	largeContext := `You are an AI assistant with extensive knowledge about AWS services. 
Here is a comprehensive guide about Amazon Bedrock:

Amazon Bedrock is a fully managed service that offers a choice of high-performing foundation models (FMs) 
from leading AI companies like AI21 Labs, Anthropic, Cohere, Meta, Mistral AI, Stability AI, and Amazon 
through a single API, along with a broad set of capabilities you need to build generative AI applications 
with security, privacy, and responsible AI.

Key Features:
1. Choice of Foundation Models - Access to multiple state-of-the-art FMs including Claude, Llama, Mistral, and more
2. Serverless Experience - No infrastructure to manage, automatic scaling
3. Private and Secure - Your data is not used to train the base models, enterprise-grade security
4. Responsible AI - Built-in safeguards and content filtering to ensure safe AI usage
5. Agents for Amazon Bedrock - Build and deploy AI agents that can take actions
6. Knowledge Bases - Connect FMs to your data sources for RAG applications
7. Fine-tuning - Customize models with your own data for better performance
8. Model Evaluation - Compare and evaluate model outputs to choose the best model

Detailed Information:

Foundation Models Available:
- Anthropic Claude: Advanced reasoning and analysis capabilities, excellent for complex tasks
- Meta Llama: Open-source models with strong performance across various tasks
- Amazon Titan: AWS's own foundation models optimized for various use cases
- Cohere: Specialized in enterprise search and text generation
- AI21 Labs Jurassic: Powerful language models for text generation
- Stability AI: Image generation and manipulation capabilities
- Mistral AI: High-performance open models

Security and Compliance:
Amazon Bedrock provides enterprise-grade security features including:
- Data encryption at rest and in transit
- VPC support for network isolation
- AWS PrivateLink for private connectivity
- IAM integration for fine-grained access control
- CloudTrail logging for audit trails
- Compliance with major standards (SOC, ISO, HIPAA, etc.)

Use Cases:
1. Content Generation: Create marketing copy, articles, product descriptions
2. Conversational AI: Build chatbots and virtual assistants
3. Text Summarization: Condense long documents into key points
4. Code Generation: Generate and explain code in multiple languages
5. Image Generation: Create images from text descriptions
6. Search and Discovery: Enhance search with semantic understanding
7. Personalization: Deliver personalized content and recommendations
8. Data Analysis: Extract insights from unstructured data

Pricing Model:
- Pay-as-you-go pricing based on input and output tokens
- No upfront costs or minimum fees
- Different pricing for different models
- Provisioned throughput available for predictable workloads
- Batch inference for cost-effective processing of large datasets

Best Practices:
1. Start with the right model for your use case
2. Use prompt engineering to optimize results
3. Implement caching for frequently used prompts
4. Monitor usage and costs with CloudWatch
5. Use guardrails to ensure safe and responsible AI
6. Test multiple models to find the best fit
7. Implement proper error handling and retry logic
8. Use streaming for better user experience

Integration Options:
- AWS SDK for programmatic access
- AWS CLI for command-line operations
- Amazon Bedrock Studio for visual development
- Integration with Amazon SageMaker for ML workflows
- Connect to Amazon Kendra for enterprise search
- Use with AWS Lambda for serverless applications
- Integration with Amazon Connect for contact centers

Knowledge Bases:
Knowledge Bases for Amazon Bedrock allows you to:
- Connect your proprietary data sources
- Implement Retrieval Augmented Generation (RAG)
- Automatically chunk and embed documents
- Store embeddings in vector databases
- Retrieve relevant context for queries
- Improve accuracy with your own data

Agents:
Agents for Amazon Bedrock enable you to:
- Create AI agents that can take actions
- Define agent instructions and capabilities
- Connect to APIs and data sources
- Execute multi-step tasks autonomously
- Handle complex workflows
- Integrate with existing systems

Model Customization:
Fine-tuning capabilities include:
- Continued pre-training for domain adaptation
- Instruction fine-tuning for specific tasks
- Parameter-efficient fine-tuning methods
- Evaluation metrics to measure improvement
- Version control for custom models
- Deployment of fine-tuned models

This comprehensive context will be cached for efficient reuse across multiple requests, 
demonstrating the cost and performance benefits of prompt caching in Amazon Bedrock.`

	fmt.Println("=== Test 1: WITHOUT Prompt Caching ===")
	testWithoutCaching(ctx, client, largeContext)

	fmt.Println("\n=== Test 2: WITH Prompt Caching (First Request - Cache Creation) ===")
	testWithCaching(ctx, client, largeContext)

	fmt.Println("\n=== Test 3: WITH Prompt Caching (Second Request - Cache Hit) ===")
	testWithCaching(ctx, client, largeContext)
}

func testWithoutCaching(ctx context.Context, client *bedrockruntime.Client, systemContext string) {
	request := Request{
		AnthropicVersion: "bedrock-2023-05-31",
		MaxTokens:        1024,
		System: []ContentBlock{
			{
				Type: "text",
				Text: systemContext,
			},
		},
		Messages: []Message{
			{
				Role: "user",
				Content: []ContentBlock{
					{
						Type: "text",
						Text: "What are the key benefits of Amazon Bedrock?",
					},
				},
			},
		},
	}

	invokeModel(ctx, client, request, "Without Caching")
}

func testWithCaching(ctx context.Context, client *bedrockruntime.Client, systemContext string) {
	request := Request{
		AnthropicVersion: "bedrock-2023-05-31",
		MaxTokens:        1024,
		System: []ContentBlock{
			{
				Type: "text",
				Text: systemContext,
				CacheControl: &CacheControl{
					Type: "ephemeral",
				},
			},
		},
		Messages: []Message{
			{
				Role: "user",
				Content: []ContentBlock{
					{
						Type: "text",
						Text: "What are the key benefits of Amazon Bedrock?",
					},
				},
			},
		},
	}

	invokeModel(ctx, client, request, "With Caching")
}

func invokeModel(ctx context.Context, client *bedrockruntime.Client, request Request, label string) {
	payload, err := json.Marshal(request)
	if err != nil {
		log.Fatalf("Failed to marshal request: %v", err)
	}

	start := time.Now()
	output, err := client.InvokeModel(ctx, &bedrockruntime.InvokeModelInput{
		ModelId:     stringPtr(modelID),
		ContentType: stringPtr("application/json"),
		Body:        payload,
	})
	duration := time.Since(start)

	if err != nil {
		log.Fatalf("Failed to invoke model: %v", err)
	}

	var response Response
	if err := json.Unmarshal(output.Body, &response); err != nil {
		log.Fatalf("Failed to unmarshal response: %v", err)
	}

	fmt.Printf("\n[%s]\n", label)
	fmt.Printf("Response Time: %v\n", duration)
	fmt.Printf("Input Tokens: %d\n", response.Usage.InputTokens)
	fmt.Printf("Cache Creation Tokens: %d\n", response.Usage.CacheCreationInputTokens)
	fmt.Printf("Cache Read Tokens: %d\n", response.Usage.CacheReadInputTokens)
	fmt.Printf("Output Tokens: %d\n", response.Usage.OutputTokens)
	
	if len(response.Content) > 0 {
		fmt.Printf("\nResponse: %s\n", response.Content[0].Text)
	}

	// Cost analysis
	fmt.Println("\n--- Cost Analysis ---")
	if response.Usage.CacheCreationInputTokens > 0 {
		fmt.Printf("Cache Creation Cost: Higher (writes to cache)\n")
	}
	if response.Usage.CacheReadInputTokens > 0 {
		fmt.Printf("Cache Read Cost: 90%% discount vs regular input tokens\n")
	}
	if response.Usage.InputTokens > 0 && response.Usage.CacheReadInputTokens == 0 && response.Usage.CacheCreationInputTokens == 0 {
		fmt.Printf("Regular Input Cost: Standard pricing\n")
	}
}

func stringPtr(s string) *string {
	return &s
}
