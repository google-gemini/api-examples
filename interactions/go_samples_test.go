// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package samples_test

import (
	"context"
	"encoding/base64"
	"fmt"
	"google.golang.org/genai"
	gaos_agents "google.golang.org/genai/interactions/models/agents"
	gaos_decisions "google.golang.org/genai/interactions/models/decisions"
	gaos_environments "google.golang.org/genai/interactions/models/environments"
	gaos_interactions "google.golang.org/genai/interactions/models/interactions"
	"google.golang.org/genai/interactions/models/operations"
	gaos_voices "google.golang.org/genai/interactions/models/voices"
	"io"
	"log"
	"net/http"
	"os"
	"testing"
	"time"
)

func TestSample_api_version_agents_get_list(t *testing.T) {
	// [START paths['/{api_version}/agents'].get:list]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	res, err := client.Agents.List(ctx, operations.ListAgentsRequest{})
	if err != nil {
		log.Fatal(err)
	}

	if res.AgentListResponse != nil {
		for _, agent := range res.AgentListResponse.Agents {
			if agent.ID != nil {
				fmt.Println(*agent.ID)
			}
		}
	}
	// [END paths['/{api_version}/agents'].get:list]
}

func TestSample_api_version_agents_post_create(t *testing.T) {
	// [START paths['/{api_version}/agents'].post:create]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	agentID := fmt.Sprintf("research-assistant-%d", time.Now().UnixNano())
	req := operations.CreateAgentRequest{
		Body: gaos_agents.Agent{
			ID:                genai.Ptr(agentID),
			BaseAgent:         genai.Ptr("antigravity-preview-09-2026"),
			Description:       genai.Ptr("A helpful research assistant."),
			SystemInstruction: genai.Ptr("You are a helpful research assistant."),
			BaseEnvironment:   genai.Ptr(gaos_agents.NewBaseEnvironment("remote")),
			Tools: []gaos_agents.AgentTool{
				gaos_agents.NewAgentTool(gaos_interactions.GoogleSearch{}),
			},
		},
	}

	res, err := client.Agents.Create(ctx, req)
	if err != nil {
		log.Fatal(err)
	}

	if res.Agent != nil && res.Agent.ID != nil {
		fmt.Println(*res.Agent.ID)
	}

	// [cleanup]
	_, _ = client.Agents.Delete(ctx, operations.DeleteAgentRequest{ID: agentID})
	// [/cleanup]
	// [END paths['/{api_version}/agents'].post:create]
}

func TestSample_api_version_agents_post_with_sources(t *testing.T) {
	// [START paths['/{api_version}/agents'].post:with_sources]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	agentID := fmt.Sprintf("data-analyst-%d", time.Now().UnixNano())
	env := gaos_interactions.Environment{
		Sources: []gaos_interactions.Source{
			{
				Type:    genai.Ptr(gaos_interactions.SourceTypeInline),
				Target:  genai.Ptr(".agents/AGENTS.md"),
				Content: genai.Ptr("Always use matplotlib for charts. Include a summary table in every report."),
			},
			{
				Type:   genai.Ptr(gaos_interactions.SourceTypeRepository),
				Source: genai.Ptr("https://github.com/my-org/analysis-templates"),
				Target: genai.Ptr("/workspace/templates"),
			},
		},
	}

	req := operations.CreateAgentRequest{
		Body: gaos_agents.Agent{
			ID:                genai.Ptr(agentID),
			BaseAgent:         genai.Ptr("antigravity-preview-09-2026"),
			SystemInstruction: genai.Ptr("You are a data analyst. Always include visualizations and export results as PDF."),
			BaseEnvironment:   genai.Ptr(gaos_agents.NewBaseEnvironment(env)),
		},
	}

	res, err := client.Agents.Create(ctx, req)
	if err != nil {
		log.Fatal(err)
	}

	if res.Agent != nil && res.Agent.ID != nil {
		fmt.Printf("Created agent: %s\n", *res.Agent.ID)
	}

	// [cleanup]
	_, _ = client.Agents.Delete(ctx, operations.DeleteAgentRequest{ID: agentID})
	// [/cleanup]
	// [END paths['/{api_version}/agents'].post:with_sources]
}

func TestSample_api_version_agents_post_fork_from_env(t *testing.T) {
	// [START paths['/{api_version}/agents'].post:fork_from_env]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	// Step 1: Set up the environment interactively.
	interactionReq := operations.CreateInteractionRequest{
		Body: operations.NewCreateInteractionRequestBody(gaos_interactions.CreateAgentInteraction{
			Agent:       gaos_interactions.AgentOption("antigravity-preview-09-2026"),
			Input:       genai.Ptr(gaos_interactions.NewInteractionsInput("Write a basic Hello World template to /workspace/template.py.")),
			Environment: genai.Ptr(gaos_interactions.NewCreateAgentInteractionEnvironment("remote")),
		}),
	}
	interactionRes, err := client.Interactions.Create(ctx, interactionReq)
	if err != nil {
		log.Fatal(err)
	}
	envID := ""
	if interactionRes.Interaction != nil && interactionRes.Interaction.EnvironmentID != nil {
		envID = *interactionRes.Interaction.EnvironmentID
	}

	// Step 2: Fork that environment into a named agent.
	agentID := fmt.Sprintf("my-data-analyst-%d", time.Now().UnixNano())
	req := operations.CreateAgentRequest{
		Body: gaos_agents.Agent{
			ID:                genai.Ptr(agentID),
			BaseAgent:         genai.Ptr("antigravity-preview-09-2026"),
			SystemInstruction: genai.Ptr("You are a data analyst. Use the template at /workspace/template.py for all reports."),
			BaseEnvironment:   genai.Ptr(gaos_agents.NewBaseEnvironment(envID)),
		},
	}
	res, err := client.Agents.Create(ctx, req)
	if err != nil {
		log.Fatal(err)
	}
	if res.Agent != nil && res.Agent.ID != nil {
		fmt.Printf("Forked agent: %s\n", *res.Agent.ID)
	}

	// [cleanup]
	_, _ = client.Agents.Delete(ctx, operations.DeleteAgentRequest{ID: agentID})
	// [/cleanup]
	// [END paths['/{api_version}/agents'].post:fork_from_env]
}

func TestSample_api_version_agents_id_delete_delete(t *testing.T) {
	// [START paths['/{api_version}/agents/{id}'].delete:delete]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	// [setup]
	agentID := fmt.Sprintf("delete-test-%d", time.Now().UnixNano())
	_, err = client.Agents.Create(ctx, operations.CreateAgentRequest{
		Body: gaos_agents.Agent{
			ID:              genai.Ptr(agentID),
			BaseAgent:       genai.Ptr("antigravity-preview-09-2026"),
			Description:     genai.Ptr("Temporary agent for deletion."),
			BaseEnvironment: genai.Ptr(gaos_agents.NewBaseEnvironment("remote")),
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	// [/setup]

	_, err = client.Agents.Delete(ctx, operations.DeleteAgentRequest{ID: agentID})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Agent deleted successfully.")
	// [END paths['/{api_version}/agents/{id}'].delete:delete]
}

func TestSample_api_version_agents_id_get_get(t *testing.T) {
	// [START paths['/{api_version}/agents/{id}'].get:get]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	// [setup]
	agentID := fmt.Sprintf("test-agent-%d", time.Now().UnixNano())
	_, err = client.Agents.Create(ctx, operations.CreateAgentRequest{
		Body: gaos_agents.Agent{
			ID:              genai.Ptr(agentID),
			BaseAgent:       genai.Ptr("antigravity-preview-09-2026"),
			Description:     genai.Ptr("A test agent."),
			BaseEnvironment: genai.Ptr(gaos_agents.NewBaseEnvironment("remote")),
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	// [/setup]

	res, err := client.Agents.Get(ctx, operations.GetAgentRequest{ID: agentID})
	if err != nil {
		log.Fatal(err)
	}

	if res.Agent != nil && res.Agent.ID != nil {
		fmt.Println(*res.Agent.ID)
	}

	// [cleanup]
	_, _ = client.Agents.Delete(ctx, operations.DeleteAgentRequest{ID: agentID})
	// [/cleanup]
	// [END paths['/{api_version}/agents/{id}'].get:get]
}

func TestSample_api_version_environments_get_list(t *testing.T) {
	// [START paths['/{api_version}/environments'].get:list]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	res, err := client.Environments.ListEnvironments(ctx, operations.ListEnvironmentsRequest{})
	if err != nil {
		log.Fatal(err)
	}

	if res.ListEnvironmentsResponse != nil {
		for _, env := range res.ListEnvironmentsResponse.Environments {
			if env.ID != "" {
				fmt.Println(env.ID)
			}
		}
	}
	// [END paths['/{api_version}/environments'].get:list]
}

func TestSample_api_version_environments_post_create(t *testing.T) {
	// [START paths['/{api_version}/environments'].post:create]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	req := operations.CreateEnvironmentRequest{
		Body: gaos_environments.CreateEnvironmentRequest{
			Sources: []gaos_interactions.Source{
				{
					Type:    genai.Ptr(gaos_interactions.SourceTypeInline),
					Target:  genai.Ptr("main.py"),
					Content: genai.Ptr("print('Hello, World!')"),
				},
			},
		},
	}

	res, err := client.Environments.CreateEnvironment(ctx, req)
	if err != nil {
		log.Fatal(err)
	}

	if res.Environment != nil && res.Environment.ID != "" {
		fmt.Println(res.Environment.ID)

		// [cleanup]
		_, _ = client.Environments.DeleteEnvironment(ctx, operations.DeleteEnvironmentRequest{ID: res.Environment.ID})
		// [/cleanup]
	}
	// [END paths['/{api_version}/environments'].post:create]
}

func TestSample_api_version_environments_post_copy(t *testing.T) {
	// [START paths['/{api_version}/environments'].post:copy]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	// [setup]
	sourceReq := operations.CreateEnvironmentRequest{
		Body: gaos_environments.CreateEnvironmentRequest{
			Sources: []gaos_interactions.Source{
				{
					Type:    genai.Ptr(gaos_interactions.SourceTypeInline),
					Target:  genai.Ptr("main.py"),
					Content: genai.Ptr("print('Hello')"),
				},
			},
		},
	}
	sourceRes, err := client.Environments.CreateEnvironment(ctx, sourceReq)
	if err != nil {
		log.Fatal(err)
	}
	if sourceRes.Environment == nil || sourceRes.Environment.ID == "" {
		log.Fatal("missing source environment ID")
	}
	sourceEnvID := sourceRes.Environment.ID
	// [/setup]

	res, err := client.Environments.CreateEnvironment(ctx, operations.CreateEnvironmentRequest{
		Body: gaos_environments.CreateEnvironmentRequest{
			FromEnvironment: genai.Ptr(sourceEnvID),
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	if res.Environment != nil && res.Environment.ID != "" {
		fmt.Println(res.Environment.ID)

		// [cleanup]
		_, _ = client.Environments.DeleteEnvironment(ctx, operations.DeleteEnvironmentRequest{ID: res.Environment.ID})
		_, _ = client.Environments.DeleteEnvironment(ctx, operations.DeleteEnvironmentRequest{ID: sourceEnvID})
		// [/cleanup]
	}
	// [END paths['/{api_version}/environments'].post:copy]
}

func TestSample_api_version_environments_environment_files_path_get_list_files(t *testing.T) {
	// [START paths['/{api_version}/environments/{environment}/files/{path}'].get:list_files]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	// [setup]
	createReq := operations.CreateEnvironmentRequest{
		Body: gaos_environments.CreateEnvironmentRequest{
			Sources: []gaos_interactions.Source{
				{
					Type:    genai.Ptr(gaos_interactions.SourceTypeInline),
					Target:  genai.Ptr("src/main.py"),
					Content: genai.Ptr("print('Hello')"),
				},
			},
		},
	}
	createRes, err := client.Environments.CreateEnvironment(ctx, createReq)
	if err != nil {
		log.Fatal(err)
	}
	if createRes.Environment == nil || createRes.Environment.ID == "" {
		log.Fatal("missing environment ID")
	}
	envID := createRes.Environment.ID
	// [/setup]

	res, err := client.Environments.Files.List(ctx, operations.GetEnvironmentFilesRequest{
		Environment: envID,
		Path:        "src",
	})
	if err != nil {
		log.Fatal(err)
	}

	if res.GetEnvironmentFilesResponse != nil {
		for _, file := range res.GetEnvironmentFilesResponse.Files {
			name := ""
			if file.Name != nil {
				name = *file.Name
			}
			fileType := ""
			if file.Type != nil {
				fileType = string(*file.Type)
			}
			var size int64
			if file.SizeBytes != nil {
				size = *file.SizeBytes
			}
			fmt.Println(name, fileType, size)
		}
	}

	// [cleanup]
	_, _ = client.Environments.DeleteEnvironment(ctx, operations.DeleteEnvironmentRequest{
		ID: envID,
	})
	// [/cleanup]
	// [END paths['/{api_version}/environments/{environment}/files/{path}'].get:list_files]
}

func TestSample_api_version_environments_environment_files_path_get_get_file(t *testing.T) {
	// [START paths['/{api_version}/environments/{environment}/files/{path}'].get:get_file]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	// [setup]
	createReq := operations.CreateEnvironmentRequest{
		Body: gaos_environments.CreateEnvironmentRequest{
			Sources: []gaos_interactions.Source{
				{
					Type:    genai.Ptr(gaos_interactions.SourceTypeInline),
					Target:  genai.Ptr("main.py"),
					Content: genai.Ptr("print('Hello')"),
				},
			},
		},
	}
	createRes, err := client.Environments.CreateEnvironment(ctx, createReq)
	if err != nil {
		log.Fatal(err)
	}
	if createRes.Environment == nil || createRes.Environment.ID == "" {
		log.Fatal("missing environment ID")
	}
	envID := createRes.Environment.ID
	// [/setup]

	res, err := client.Environments.Files.List(ctx, operations.GetEnvironmentFilesRequest{
		Environment: envID,
		Path:        "main.py",
	})
	if err != nil {
		log.Fatal(err)
	}

	if res.GetEnvironmentFilesResponse != nil {
		for _, file := range res.GetEnvironmentFilesResponse.Files {
			name := ""
			if file.Name != nil {
				name = *file.Name
			}
			var size int64
			if file.SizeBytes != nil {
				size = *file.SizeBytes
			}
			fmt.Println(name, size)
		}
	}

	// [cleanup]
	_, _ = client.Environments.DeleteEnvironment(ctx, operations.DeleteEnvironmentRequest{
		ID: envID,
	})
	// [/cleanup]
	// [END paths['/{api_version}/environments/{environment}/files/{path}'].get:get_file]
}

func TestSample_api_version_environments_id_delete_delete(t *testing.T) {
	// [START paths['/{api_version}/environments/{id}'].delete:delete]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	// [setup]
	createReq := operations.CreateEnvironmentRequest{
		Body: gaos_environments.CreateEnvironmentRequest{
			Sources: []gaos_interactions.Source{
				{
					Type:    genai.Ptr(gaos_interactions.SourceTypeInline),
					Target:  genai.Ptr("main.py"),
					Content: genai.Ptr("print('Hello')"),
				},
			},
		},
	}
	createRes, err := client.Environments.CreateEnvironment(ctx, createReq)
	if err != nil {
		log.Fatal(err)
	}
	if createRes.Environment == nil || createRes.Environment.ID == "" {
		log.Fatal("missing environment ID")
	}
	envID := createRes.Environment.ID
	// [/setup]

	_, err = client.Environments.DeleteEnvironment(ctx, operations.DeleteEnvironmentRequest{
		ID: envID,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Environment deleted successfully.")
	// [END paths['/{api_version}/environments/{id}'].delete:delete]
}

func TestSample_api_version_environments_id_get_get(t *testing.T) {
	// [START paths['/{api_version}/environments/{id}'].get:get]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	// [setup]
	createReq := operations.CreateEnvironmentRequest{
		Body: gaos_environments.CreateEnvironmentRequest{
			Sources: []gaos_interactions.Source{
				{
					Type:    genai.Ptr(gaos_interactions.SourceTypeInline),
					Target:  genai.Ptr("main.py"),
					Content: genai.Ptr("print('Hello')"),
				},
			},
		},
	}
	createRes, err := client.Environments.CreateEnvironment(ctx, createReq)
	if err != nil {
		log.Fatal(err)
	}
	if createRes.Environment == nil || createRes.Environment.ID == "" {
		log.Fatal("missing environment ID")
	}
	envID := createRes.Environment.ID
	// [/setup]

	res, err := client.Environments.GetEnvironment(ctx, operations.GetEnvironmentRequest{
		ID: envID,
	})
	if err != nil {
		log.Fatal(err)
	}

	if res.Environment != nil && res.Environment.ID != "" {
		fmt.Println(res.Environment.ID)
	}

	// [cleanup]
	_, _ = client.Environments.DeleteEnvironment(ctx, operations.DeleteEnvironmentRequest{
		ID: envID,
	})
	// [/cleanup]
	// [END paths['/{api_version}/environments/{id}'].get:get]
}

func TestSample_api_version_interactions_post_simple(t *testing.T) {
	// [START paths['/{api_version}/interactions'].post:simple]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput("Hello, how are you?")),
	})

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
	// [END paths['/{api_version}/interactions'].post:simple]
}

func TestSample_api_version_interactions_post_multi_turn(t *testing.T) {
	// [START paths['/{api_version}/interactions'].post:multi_turn]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	history := []gaos_interactions.Step{
		gaos_interactions.NewStep(gaos_interactions.UserInputStep{
			Content: []gaos_interactions.Content{
				gaos_interactions.NewContent(gaos_interactions.TextContent{
					Text: "Hello!",
				}),
			},
		}),
		gaos_interactions.NewStep(gaos_interactions.ModelOutputStep{
			Content: []gaos_interactions.Content{
				gaos_interactions.NewContent(gaos_interactions.TextContent{
					Text: "Hi there! How can I help you today?",
				}),
			},
		}),
		gaos_interactions.NewStep(gaos_interactions.UserInputStep{
			Content: []gaos_interactions.Content{
				gaos_interactions.NewContent(gaos_interactions.TextContent{
					Text: "What is the capital of France?",
				}),
			},
		}),
	}

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput(history)),
	})

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
	// [END paths['/{api_version}/interactions'].post:multi_turn]
}

func TestSample_api_version_interactions_post_multimodal_image(t *testing.T) {
	// [START paths['/{api_version}/interactions'].post:multimodal_image]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	contents := []gaos_interactions.Content{
		gaos_interactions.NewContent(gaos_interactions.TextContent{
			Text: "What is in this picture?",
		}),
		gaos_interactions.NewContent(gaos_interactions.ImageContent{
			Data:     genai.Ptr("BASE64_ENCODED_IMAGE"),
			MimeType: gaos_interactions.ImageContentMimeTypeImagePng.ToPointer(),
		}),
	}

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput(contents)),
	})

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
	// [END paths['/{api_version}/interactions'].post:multimodal_image]
}

func TestSample_api_version_interactions_post_function_calling(t *testing.T) {
	// [START paths['/{api_version}/interactions'].post:function_calling]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	function := gaos_interactions.Function{
		Name:        genai.Ptr("get_weather"),
		Description: genai.Ptr("Get the current weather in a given location"),
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"location": map[string]any{
					"type":        "string",
					"description": "The city and state, e.g. San Francisco, CA",
				},
			},
			"required": []string{"location"},
		},
	}

	tool := gaos_interactions.NewTool(function)

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput("What is the weather like in Boston, MA?")),
		Tools: []gaos_interactions.Tool{tool},
	})

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil {
		for _, step := range res.Interaction.Steps {
			if step.FunctionCallStep != nil {
				fmt.Println("Function Call:", step.FunctionCallStep.Name)
				fmt.Println("Arguments:", step.FunctionCallStep.Arguments)
			}
		}
	}
	// [END paths['/{api_version}/interactions'].post:function_calling]
}

func TestSample_api_version_interactions_post_deep_research(t *testing.T) {
	// [START paths['/{api_version}/interactions'].post:deep_research]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateAgentInteraction{
		Agent:      gaos_interactions.AgentOption("deep-research-preview-04-2026"),
		Input:      genai.Ptr(gaos_interactions.NewInteractionsInput("find a cure to cancer")),
		Background: genai.Ptr(true),
	})

	req := operations.CreateInteractionRequest{
		Body: body,
	}

	res, err := client.Interactions.Create(ctx, req)
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil {
		fmt.Println(res.Interaction.Status)
	}
	// [END paths['/{api_version}/interactions'].post:deep_research]
}

func TestSample_api_version_interactions_post_antigravity(t *testing.T) {
	// [START paths['/{api_version}/interactions'].post:antigravity]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateAgentInteraction{
		Agent:       gaos_interactions.AgentOption("antigravity-preview-09-2026"),
		Input:       genai.Ptr(gaos_interactions.NewInteractionsInput("Read Hacker News, summarize the top 5 stories, and save results as a markdown file.")),
		Environment: genai.Ptr(gaos_interactions.NewCreateAgentInteractionEnvironment("remote")),
	})

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
	// [END paths['/{api_version}/interactions'].post:antigravity]
}

func TestSample_api_version_interactions_post_reuse_env(t *testing.T) {
	// [START paths['/{api_version}/interactions'].post:reuse_env]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	// Step 1: Create an interaction with a fresh remote environment.
	body1 := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateAgentInteraction{
		Agent:       gaos_interactions.AgentOption("antigravity-preview-09-2026"),
		Input:       genai.Ptr(gaos_interactions.NewInteractionsInput("Write a hello world script at /workspace/hello.py.")),
		Environment: genai.Ptr(gaos_interactions.NewCreateAgentInteractionEnvironment("remote")),
	})

	res1, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body1})
	if err != nil {
		log.Fatal(err)
	}

	if res1.Interaction == nil || res1.Interaction.EnvironmentID == nil {
		log.Fatal("No environment ID returned")
	}
	fmt.Printf("Environment ID: %s\n", *res1.Interaction.EnvironmentID)

	// Step 2: Reuse the same environment in a follow-up interaction.
	body2 := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateAgentInteraction{
		Agent:                 gaos_interactions.AgentOption("antigravity-preview-09-2026"),
		Input:                 genai.Ptr(gaos_interactions.NewInteractionsInput("Modify the script to accept a name argument and greet the user.")),
		Environment:           genai.Ptr(gaos_interactions.NewCreateAgentInteractionEnvironment(*res1.Interaction.EnvironmentID)),
		PreviousInteractionID: res1.Interaction.ID,
	})

	res2, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body2})
	if err != nil {
		log.Fatal(err)
	}

	if res2.Interaction != nil && res2.Interaction.OutputText != nil {
		fmt.Println(*res2.Interaction.OutputText)
	}
	// [END paths['/{api_version}/interactions'].post:reuse_env]
}

func TestSample_api_version_interactions_post_with_sources(t *testing.T) {
	// [START paths['/{api_version}/interactions'].post:with_sources]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	env := gaos_interactions.Environment{
		Sources: []gaos_interactions.Source{
			{
				Type:   genai.Ptr(gaos_interactions.SourceTypeRepository),
				Source: genai.Ptr("https://github.com/octocat/Spoon-Knife"),
				Target: genai.Ptr("/workspace/repo"),
			},
			{
				Type:    genai.Ptr(gaos_interactions.SourceTypeInline),
				Content: genai.Ptr("Focus on Python files only."),
				Target:  genai.Ptr("/workspace/notes.txt"),
			},
		},
	}

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateAgentInteraction{
		Agent:       gaos_interactions.AgentOption("antigravity-preview-09-2026"),
		Input:       genai.Ptr(gaos_interactions.NewInteractionsInput("List all files under /workspace and summarize what you find.")),
		Environment: genai.Ptr(gaos_interactions.NewCreateAgentInteractionEnvironment(env)),
	})

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
	// [END paths['/{api_version}/interactions'].post:with_sources]
}

func TestSample_api_version_interactions_post_custom_agent(t *testing.T) {
	// [START paths['/{api_version}/interactions'].post:custom_agent]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	// Step 1: Create a custom agent.
	agentID := fmt.Sprintf("code-reviewer-%d", time.Now().UnixNano())
	baseEnv := gaos_interactions.Environment{
		Sources: []gaos_interactions.Source{
			{
				Type:   genai.Ptr(gaos_interactions.SourceTypeRepository),
				Source: genai.Ptr("https://github.com/octocat/Spoon-Knife"),
				Target: genai.Ptr("/workspace/repo"),
			},
		},
	}

	_, err = client.Agents.Create(ctx, operations.CreateAgentRequest{
		Body: gaos_agents.Agent{
			ID:                genai.Ptr(agentID),
			BaseAgent:         genai.Ptr("antigravity-preview-09-2026"),
			SystemInstruction: genai.Ptr("You are a senior code reviewer. Check every file for bugs, style issues, and security vulnerabilities."),
			BaseEnvironment:   genai.Ptr(gaos_agents.NewBaseEnvironment(baseEnv)),
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	// Step 2: Use the custom agent.
	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateAgentInteraction{
		Agent:       gaos_interactions.AgentOption(agentID),
		Input:       genai.Ptr(gaos_interactions.NewInteractionsInput("Review the latest changes in /workspace/repo/src and file a summary.")),
		Environment: genai.Ptr(gaos_interactions.NewCreateAgentInteractionEnvironment("remote")),
	})

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}

	// [cleanup]
	_, _ = client.Agents.Delete(ctx, operations.DeleteAgentRequest{ID: agentID})
	// [/cleanup]
	// [END paths['/{api_version}/interactions'].post:custom_agent]
}

func TestSample_api_version_interactions_id_delete_delete(t *testing.T) {
	// [START paths['/{api_version}/interactions/{id}'].delete:delete]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	// [setup]
	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput("Hello")),
	})
	createReq := operations.CreateInteractionRequest{
		Body: body,
	}

	created, err := client.Interactions.Create(ctx, createReq)
	if err != nil {
		log.Fatal(err)
	}
	if created.Interaction == nil || created.Interaction.ID == nil {
		log.Fatal("failed to create interaction in setup")
	}
	interactionID := *created.Interaction.ID
	// [/setup]

	req := operations.DeleteInteractionRequest{
		ID: interactionID,
	}

	_, err = client.Interactions.Delete(
		ctx,
		req,
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Interaction deleted successfully.")
	// [END paths['/{api_version}/interactions/{id}'].delete:delete]
}

func TestSample_api_version_interactions_id_get_get(t *testing.T) {
	// [START paths['/{api_version}/interactions/{id}'].get:get]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	// [setup]
	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput("Say hello.")),
	})
	created, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}
	if created.Interaction == nil || created.Interaction.ID == nil {
		log.Fatal("No interaction ID returned")
	}
	// [/setup]

	interaction, err := client.Interactions.Get(ctx, operations.GetInteractionByIDRequest{
		ID: *created.Interaction.ID,
	})
	if err != nil {
		log.Fatal(err)
	}

	if interaction.Interaction != nil {
		fmt.Println(interaction.Interaction.Status)
	}
	// [END paths['/{api_version}/interactions/{id}'].get:get]
}

func TestSample_api_version_interactions_id_cancel_post_cancel(t *testing.T) {
	// [START paths['/{api_version}/interactions/{id}/cancel'].post:cancel]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	// [setup]
	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model:      gaos_interactions.Model("gemini-4-hydrogen"),
		Input:      genai.Ptr(gaos_interactions.NewInteractionsInput("Write a long essay about the history of computing.")),
		Background: genai.Ptr(true),
	})
	createReq := operations.CreateInteractionRequest{
		Body: body,
	}

	created, err := client.Interactions.Create(ctx, createReq)
	if err != nil {
		log.Fatal(err)
	}
	if created.Interaction == nil || created.Interaction.ID == nil {
		log.Fatal("failed to create interaction in setup")
	}
	interactionID := *created.Interaction.ID
	// [/setup]

	req := operations.CancelInteractionByIDRequest{
		ID: interactionID,
	}

	res, err := client.Interactions.Cancel(
		ctx,
		req,
	)
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil {
		fmt.Println(res.Interaction.Status)
	}
	// [END paths['/{api_version}/interactions/{id}/cancel'].post:cancel]
}

func TestSample_schema_CodeExecution_code_execution(t *testing.T) {
	// [START components.schemas.CodeExecution:code_execution]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	tool := gaos_interactions.NewTool(gaos_interactions.CodeExecution{})

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput("Calculate the first 10 Fibonacci numbers")),
		Tools: []gaos_interactions.Tool{tool},
	})

	req := operations.CreateInteractionRequest{
		Body: body,
	}

	res, err := client.Interactions.Create(ctx, req)
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
	// [END components.schemas.CodeExecution:code_execution]
}

func TestSample_schema_ComputerUse_computer_use(t *testing.T) {
	// [START components.schemas.ComputerUse:computer_use]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	tool := gaos_interactions.NewTool(gaos_interactions.ComputerUse{})

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput("Find a flight to Tokyo")),
		Tools: []gaos_interactions.Tool{tool},
	})

	req := operations.CreateInteractionRequest{
		Body: body,
	}

	res, err := client.Interactions.Create(ctx, req)
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
	// [END components.schemas.ComputerUse:computer_use]
}

func TestSample_schema_FileSearch_file_search(t *testing.T) {
	// [START components.schemas.FileSearch:file_search]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	// [setup]
	store, err := client.FileSearchStores.Create(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}
	// [/setup]

	tool := gaos_interactions.NewTool(gaos_interactions.FileSearch{
		FileSearchStoreNames: []string{store.Name},
	})

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput("What documents are available?")),
		Tools: []gaos_interactions.Tool{tool},
	})

	req := operations.CreateInteractionRequest{
		Body: body,
	}

	res, err := client.Interactions.Create(ctx, req)
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}

	// [cleanup]
	_ = client.FileSearchStores.Delete(ctx, store.Name, nil)
	// [/cleanup]
	// [END components.schemas.FileSearch:file_search]
}

func TestSample_schema_Function_function_calling(t *testing.T) {
	// [START components.schemas.Function:function_calling]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	function := gaos_interactions.Function{
		Name:        genai.Ptr("get_weather"),
		Description: genai.Ptr("Get the current weather in a given location"),
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"location": map[string]any{
					"type":        "string",
					"description": "The city and state, e.g. San Francisco, CA",
				},
			},
			"required": []string{"location"},
		},
	}

	tool := gaos_interactions.NewTool(function)

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput("What is the weather like in Boston, MA?")),
		Tools: []gaos_interactions.Tool{tool},
	})

	req := operations.CreateInteractionRequest{
		Body: body,
	}

	res, err := client.Interactions.Create(ctx, req)
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil {
		for _, step := range res.Interaction.Steps {
			if step.FunctionCallStep != nil {
				fmt.Println("Function Call:", step.FunctionCallStep.Name)
				fmt.Println("Arguments:", step.FunctionCallStep.Arguments)
			}
		}
	}
	// [END components.schemas.Function:function_calling]
}

func TestSample_schema_GoogleMaps_google_maps(t *testing.T) {
	// [START components.schemas.GoogleMaps:google_maps]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	tool := gaos_interactions.NewTool(gaos_interactions.GoogleMaps{
		Latitude:  genai.Ptr(37.7749),
		Longitude: genai.Ptr(-122.4194),
	})

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput("What is the best food near me?")),
		Tools: []gaos_interactions.Tool{tool},
	})

	req := operations.CreateInteractionRequest{
		Body: body,
	}

	res, err := client.Interactions.Create(ctx, req)
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
	// [END components.schemas.GoogleMaps:google_maps]
}

func TestSample_schema_GoogleSearch_google_search(t *testing.T) {
	// [START components.schemas.GoogleSearch:google_search]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	tool := gaos_interactions.NewTool(gaos_interactions.GoogleSearch{})

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput("Who is the current president of France?")),
		Tools: []gaos_interactions.Tool{tool},
	})

	req := operations.CreateInteractionRequest{
		Body: body,
	}

	res, err := client.Interactions.Create(ctx, req)
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
	// [END components.schemas.GoogleSearch:google_search]
}

func TestSample_schema_McpServer_mcp_server(t *testing.T) {
	// [START components.schemas.McpServer:mcp_server]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	mcpServer := gaos_interactions.MCPServer{
		Name: genai.Ptr("weather_service"),
		URL:  genai.Ptr("https://gemini-api-demos.uc.r.appspot.com/mcp"),
	}
	tool := gaos_interactions.NewTool(mcpServer)

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput("Today is 12-05-2025, what is the temperature today in London?")),
		Tools: []gaos_interactions.Tool{tool},
	})

	req := operations.CreateInteractionRequest{
		Body: body,
	}

	res, err := client.Interactions.Create(ctx, req)
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
	// [END components.schemas.McpServer:mcp_server]
}

func TestSample_schema_UrlContext_url_context(t *testing.T) {
	// [START components.schemas.UrlContext:url_context]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	tool := gaos_interactions.NewTool(gaos_interactions.URLContext{})

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput("Summarize https://www.example.com")),
		Tools: []gaos_interactions.Tool{tool},
	})

	req := operations.CreateInteractionRequest{
		Body: body,
	}

	res, err := client.Interactions.Create(ctx, req)
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
	// [END components.schemas.UrlContext:url_context]
}

func TestSample_api_version_voices_get_list(t *testing.T) {
	// [START paths['/{api_version}/voices'].get:list]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	res, err := client.Voices.List(ctx, operations.ListVoicesRequest{})
	if err != nil {
		log.Fatal(err)
	}

	if res.ListVoicesResponse != nil {
		for _, voice := range res.ListVoicesResponse.Voices {
			if voice.ID != nil && voice.DisplayName != nil {
				fmt.Println(*voice.ID, *voice.DisplayName)
			}
		}
	}
	// [END paths['/{api_version}/voices'].get:list]
}

func TestSample_api_version_voices_post_create(t *testing.T) {
	// [START paths['/{api_version}/voices'].post:create]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	req := operations.CreateVoiceRequest{
		Body: gaos_voices.CreateVoiceRequest{
			Store: genai.Ptr(true),
			Voice: gaos_voices.VoiceInput{
				Type:         gaos_voices.VoiceTypePrompted,
				DisplayName:  genai.Ptr("Warm Narrator"),
				LanguageCode: genai.Ptr("en-US"),
				Prompted: &gaos_voices.PromptedVoice{
					Input: "A warm, friendly narrator voice with a calm pace.",
				},
			},
		},
	}

	res, err := client.Voices.Create(ctx, req)
	if err != nil {
		log.Fatal(err)
	}

	if res.Voice != nil && res.Voice.ID != nil {
		fmt.Println(*res.Voice.ID)
	}

	// [cleanup]
	if res.Voice != nil && res.Voice.ID != nil {
		_, _ = client.Voices.Delete(ctx, operations.DeleteVoiceRequest{ID: *res.Voice.ID})
	}
	// [/cleanup]
	// [END paths['/{api_version}/voices'].post:create]
}

func TestSample_api_version_voices_voicesid_get_get(t *testing.T) {
	// [START paths['/{api_version}/voices/{voicesId}'].get:get]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	res, err := client.Voices.Get(ctx, operations.GetVoiceRequest{
		ID: "voice_abc123",
	})
	if err != nil {
		log.Fatal(err)
	}

	if res.Voice != nil && res.Voice.ID != nil && res.Voice.DisplayName != nil {
		fmt.Println(*res.Voice.ID, *res.Voice.DisplayName)
	}
	// [END paths['/{api_version}/voices/{voicesId}'].get:get]
}

func TestSample_api_version_voices_voicesid_delete_delete(t *testing.T) {
	// [START paths['/{api_version}/voices/{voicesId}'].delete:delete]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	_, err = client.Voices.Delete(ctx, operations.DeleteVoiceRequest{
		ID: "voice_abc123",
	})
	if err != nil {
		log.Fatal(err)
	}
	// [END paths['/{api_version}/voices/{voicesId}'].delete:delete]
}

func TestSample_api_version_decisions_post_noul(t *testing.T) {
	// [START paths['/{api_version}/decisions'].post:noul]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	req := operations.CreateDecisionRequest{
		Body: gaos_decisions.CreateDecisionRequest{
			Model: "gemini-decision-2",
			Input: gaos_decisions.NewInput("Customer message: Hi, I was charged twice for my monthly subscription this morning. Can you refund the duplicate charge?"),
			Questions: map[string]gaos_decisions.Question{
				"needs_billing_refund": gaos_decisions.NewQuestion(gaos_decisions.NoulQuestion{
					Instructions: gaos_decisions.NewNoulQuestionInstructions("Determine whether the customer is requesting a billing refund."),
					Criteria: &gaos_decisions.NoulCriteria{
						TrueDescription:  genai.Ptr("The customer explicitly asks for a refund or reversal of a charge."),
						FalseDescription: genai.Ptr("The customer is asking a general question or reporting a non-billing issue."),
					},
				}),
			},
		},
	}

	res, err := client.Decisions.Create(ctx, req)
	if err != nil {
		log.Fatal(err)
	}

	if res.CreateDecisionResponse != nil {
		if answer, ok := res.CreateDecisionResponse.Answers["needs_billing_refund"]; ok && answer.NoulAnswer != nil {
			fmt.Printf("P(true)=%v, confidence=%v\n", answer.NoulAnswer.GetNoul(), answer.NoulAnswer.GetConfidence())
		}
	}
	// [END paths['/{api_version}/decisions'].post:noul]
	if res.CreateDecisionResponse == nil {
		t.Fatal("expected non-nil CreateDecisionResponse")
	}
	answer, ok := res.CreateDecisionResponse.Answers["needs_billing_refund"]
	if !ok || answer.NoulAnswer == nil {
		t.Fatalf("expected non-nil NoulAnswer for needs_billing_refund, got %+v", answer)
	}
	if answer.NoulAnswer.Noul <= 0.5 || answer.NoulAnswer.Confidence <= 0.5 {
		t.Fatalf("expected noul > 0.5 and confidence > 0.5, got noul=%v confidence=%v", answer.NoulAnswer.Noul, answer.NoulAnswer.Confidence)
	}
}

func TestSample_api_version_decisions_post_choice(t *testing.T) {
	// [START paths['/{api_version}/decisions'].post:choice]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	req := operations.CreateDecisionRequest{
		Body: gaos_decisions.CreateDecisionRequest{
			Model: "gemini-decision-2",
			Input: gaos_decisions.NewInput("Customer message: Every time I click Export to PDF, the app freezes and crashes with error code 504."),
			Questions: map[string]gaos_decisions.Question{
				"ticket_route": gaos_decisions.NewQuestion(gaos_decisions.ChoiceQuestion{
					Instructions: gaos_decisions.NewChoiceQuestionInstructions("Route the support ticket to the most appropriate team."),
					Criteria: map[string]string{
						"billing":           "Invoices, charges, refunds, or subscription plan changes.",
						"technical_support": "Bugs, crashes, errors, or product functionality issues.",
						"account_access":    "Login, password reset, or two-factor authentication issues.",
					},
				}),
			},
		},
	}

	res, err := client.Decisions.Create(ctx, req)
	if err != nil {
		log.Fatal(err)
	}

	if res.CreateDecisionResponse != nil {
		if answer, ok := res.CreateDecisionResponse.Answers["ticket_route"]; ok && answer.ChoiceAnswer != nil {
			fmt.Printf("choice=%s, confidence=%v, probabilities=%v\n", answer.ChoiceAnswer.GetChoice(), answer.ChoiceAnswer.GetConfidence(), answer.ChoiceAnswer.GetProbabilities())
		}
	}
	// [END paths['/{api_version}/decisions'].post:choice]
	if res.CreateDecisionResponse == nil {
		t.Fatal("expected non-nil CreateDecisionResponse")
	}
	answer, ok := res.CreateDecisionResponse.Answers["ticket_route"]
	if !ok || answer.ChoiceAnswer == nil {
		t.Fatalf("expected non-nil ChoiceAnswer for ticket_route, got %+v", answer)
	}
	if answer.ChoiceAnswer.Choice != "technical_support" {
		t.Fatalf("expected choice=technical_support, got %q", answer.ChoiceAnswer.Choice)
	}
	if answer.ChoiceAnswer.Probabilities["technical_support"] <= 0.5 {
		t.Fatalf("expected P(technical_support) > 0.5, got %v", answer.ChoiceAnswer.Probabilities["technical_support"])
	}
}

func TestSample_api_version_decisions_post_score(t *testing.T) {
	// [START paths['/{api_version}/decisions'].post:score]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	req := operations.CreateDecisionRequest{
		Body: gaos_decisions.CreateDecisionRequest{
			Model: "gemini-decision-2",
			Input: gaos_decisions.NewInput("Draft reply: Duplicate charge refunded ($19.99) to your Visa ending in 4242. It will appear on your statement within 3-5 business days."),
			Questions: map[string]gaos_decisions.Question{
				"clarity": gaos_decisions.NewQuestion(gaos_decisions.ScoreQuestion{
					Instructions: gaos_decisions.NewScoreQuestionInstructions("Score the clarity and actionability of the customer support reply."),
					Criteria: []string{
						"Unclear, confusing, or missing key details.",
						"Partially clear, but leaves important questions unanswered.",
						"Clear, concise, and gives concrete details and timeline.",
					},
				}),
			},
		},
	}

	res, err := client.Decisions.Create(ctx, req)
	if err != nil {
		log.Fatal(err)
	}

	if res.CreateDecisionResponse != nil {
		if answer, ok := res.CreateDecisionResponse.Answers["clarity"]; ok && answer.ScoreAnswer != nil {
			fmt.Printf("score=%v, confidence=%v, probabilities=%v\n", answer.ScoreAnswer.GetScore(), answer.ScoreAnswer.GetConfidence(), answer.ScoreAnswer.GetProbabilities())
		}
	}
	// [END paths['/{api_version}/decisions'].post:score]
	if res.CreateDecisionResponse == nil {
		t.Fatal("expected non-nil CreateDecisionResponse")
	}
	answer, ok := res.CreateDecisionResponse.Answers["clarity"]
	if !ok || answer.ScoreAnswer == nil {
		t.Fatalf("expected non-nil ScoreAnswer for clarity, got %+v", answer)
	}
	if answer.ScoreAnswer.Score <= 1.0 {
		t.Fatalf("expected score > 1.0, got %v", answer.ScoreAnswer.Score)
	}
	if len(answer.ScoreAnswer.Probabilities) != 3 {
		t.Fatalf("expected 3 score probabilities, got %v", answer.ScoreAnswer.Probabilities)
	}
}

func TestSample_api_version_decisions_post_batch(t *testing.T) {
	// [START paths['/{api_version}/decisions'].post:batch]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	req := operations.CreateDecisionRequest{
		Body: gaos_decisions.CreateDecisionRequest{
			Model: "gemini-decision-2",
			Input: gaos_decisions.NewInput("Customer message: Production API requests have been failing with 503 errors for the past 20 minutes, blocking all checkout traffic!"),
			Questions: map[string]gaos_decisions.Question{
				"is_outage": gaos_decisions.NewQuestion(gaos_decisions.NoulQuestion{
					Instructions: gaos_decisions.NewNoulQuestionInstructions("Determine whether the customer is reporting an active production outage."),
				}),
				"priority": gaos_decisions.NewQuestion(gaos_decisions.ChoiceQuestion{
					Instructions: gaos_decisions.NewChoiceQuestionInstructions("Select the incident priority level."),
					Criteria: map[string]string{
						"p1_critical": "Production outage blocking core business traffic.",
						"p2_high":     "Major feature degraded with a workaround available.",
						"p3_normal":   "Minor bug or general question.",
					},
				}),
				"urgency": gaos_decisions.NewQuestion(gaos_decisions.ScoreQuestion{
					Instructions: gaos_decisions.NewScoreQuestionInstructions("Rate the urgency of immediate escalation."),
					Criteria: []string{
						"Routine inquiry, standard SLA.",
						"Time-sensitive issue needing same-day follow-up.",
						"Immediate escalation required for active production impact.",
					},
				}),
			},
		},
	}

	res, err := client.Decisions.Create(ctx, req)
	if err != nil {
		log.Fatal(err)
	}

	if res.CreateDecisionResponse != nil {
		for questionID, answer := range res.CreateDecisionResponse.Answers {
			if answer.NoulAnswer != nil {
				fmt.Printf("%s: P(true)=%v\n", questionID, answer.NoulAnswer.GetNoul())
			} else if answer.ChoiceAnswer != nil {
				fmt.Printf("%s: choice=%s\n", questionID, answer.ChoiceAnswer.GetChoice())
			} else if answer.ScoreAnswer != nil {
				fmt.Printf("%s: score=%v\n", questionID, answer.ScoreAnswer.GetScore())
			}
		}
	}
	// [END paths['/{api_version}/decisions'].post:batch]
	if res.CreateDecisionResponse == nil {
		t.Fatal("expected non-nil CreateDecisionResponse")
	}
	outage, ok := res.CreateDecisionResponse.Answers["is_outage"]
	if !ok || outage.NoulAnswer == nil || outage.NoulAnswer.Noul <= 0.5 {
		t.Fatalf("expected is_outage noul > 0.5, got %+v", outage)
	}
	priority, ok := res.CreateDecisionResponse.Answers["priority"]
	if !ok || priority.ChoiceAnswer == nil || priority.ChoiceAnswer.Choice != "p1_critical" {
		t.Fatalf("expected priority choice=p1_critical, got %+v", priority)
	}
	urgency, ok := res.CreateDecisionResponse.Answers["urgency"]
	if !ok || urgency.ScoreAnswer == nil || urgency.ScoreAnswer.Score <= 1.0 {
		t.Fatalf("expected urgency score > 1.0, got %+v", urgency)
	}
}

// Samples for document processing options (go/genai-api-rfc-201).

// download saves url to path. It's only used in the samples' setup sections.
func download(url, path string) {
	resp, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		log.Fatalf("downloading %s: %s", url, resp.Status)
	}
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if _, err := io.Copy(f, resp.Body); err != nil {
		log.Fatal(err)
	}
}

// checkInteraction fails the test unless the interaction completed with output text.
func checkInteraction(t *testing.T, res *operations.CreateInteractionResponse) {
	t.Helper()
	if res.Interaction == nil {
		t.Fatal("no interaction in response")
	}
	if got := res.Interaction.Status; got != gaos_interactions.InteractionStatusCompleted {
		t.Errorf("status = %q, want %q", got, gaos_interactions.InteractionStatusCompleted)
	}
	if res.Interaction.OutputText == nil || *res.Interaction.OutputText == "" {
		t.Error("output text is empty")
	}
}

func TestSample_api_version_interactions_post_document(t *testing.T) {
	// The samples read and write files relative to the working directory.
	t.Chdir(t.TempDir())

	// [START paths['/{api_version}/interactions'].post:document]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	// [setup]
	download("https://www.berkshirehathaway.com/letters/2023ltr.pdf", "report.pdf")
	// [/setup]

	data, err := os.ReadFile("report.pdf")
	if err != nil {
		log.Fatal(err)
	}

	contents := []gaos_interactions.Content{
		gaos_interactions.NewContent(gaos_interactions.TextContent{
			Text: "Summarize this document.",
		}),
		gaos_interactions.NewContent(gaos_interactions.DocumentContent{
			Data:     genai.Ptr(base64.StdEncoding.EncodeToString(data)),
			MimeType: gaos_interactions.DocumentContentMimeTypeApplicationPdf.ToPointer(),
		}),
	}

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput(contents)),
	})

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
	// [END paths['/{api_version}/interactions'].post:document]
	checkInteraction(t, res)
}

func TestSample_api_version_interactions_post_document_page_range(t *testing.T) {
	// The samples read and write files relative to the working directory.
	t.Chdir(t.TempDir())

	// [START paths['/{api_version}/interactions'].post:document_page_range]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	// [setup]
	download("https://www.berkshirehathaway.com/letters/2023ltr.pdf", "report.pdf")
	// [/setup]

	data, err := os.ReadFile("report.pdf")
	if err != nil {
		log.Fatal(err)
	}

	contents := []gaos_interactions.Content{
		gaos_interactions.NewContent(gaos_interactions.TextContent{
			Text: "Summarize these pages.",
		}),
		gaos_interactions.NewContent(gaos_interactions.DocumentContent{
			Data:     genai.Ptr(base64.StdEncoding.EncodeToString(data)),
			MimeType: gaos_interactions.DocumentContentMimeTypeApplicationPdf.ToPointer(),
			// Only send pages 2 through 3 (1-indexed, inclusive).
			Processing: genai.Ptr(gaos_interactions.NewDocumentProcessing(
				gaos_interactions.NewDocumentMediaProcessing(gaos_interactions.DocumentStaticMediaProcessing{
					PageOptions: &gaos_interactions.PageProcessingOptions{
						StartPage: genai.Ptr(2),
						EndPage:   genai.Ptr(3),
					},
				}),
			)),
		}),
	}

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput(contents)),
	})

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
	// [END paths['/{api_version}/interactions'].post:document_page_range]
	checkInteraction(t, res)
}

func TestSample_api_version_interactions_post_document_text_only(t *testing.T) {
	// The samples read and write files relative to the working directory.
	t.Chdir(t.TempDir())

	// [START paths['/{api_version}/interactions'].post:document_text_only]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	// [setup]
	download("https://www.berkshirehathaway.com/letters/2023ltr.pdf", "report.pdf")
	// [/setup]

	data, err := os.ReadFile("report.pdf")
	if err != nil {
		log.Fatal(err)
	}

	contents := []gaos_interactions.Content{
		gaos_interactions.NewContent(gaos_interactions.TextContent{
			Text: "List the section headings.",
		}),
		gaos_interactions.NewContent(gaos_interactions.DocumentContent{
			Data:     genai.Ptr(base64.StdEncoding.EncodeToString(data)),
			MimeType: gaos_interactions.DocumentContentMimeTypeApplicationPdf.ToPointer(),
			// Send the extracted page text, without page images.
			Processing: genai.Ptr(gaos_interactions.NewDocumentProcessing(
				gaos_interactions.NewDocumentMediaProcessing(gaos_interactions.DocumentStaticMediaProcessing{
					PageOptions: &gaos_interactions.PageProcessingOptions{
						ContentLayers: []gaos_interactions.PageProcessingOptionsContentLayer{
							gaos_interactions.PageProcessingOptionsContentLayerPageText,
						},
					},
				}),
			)),
		}),
	}

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput(contents)),
	})

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
	// [END paths['/{api_version}/interactions'].post:document_text_only]
	checkInteraction(t, res)
}

func TestSample_api_version_interactions_post_document_resolution(t *testing.T) {
	// The samples read and write files relative to the working directory.
	t.Chdir(t.TempDir())

	// [START paths['/{api_version}/interactions'].post:document_resolution]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	// [setup]
	download("https://www.berkshirehathaway.com/letters/2023ltr.pdf", "report.pdf")
	// [/setup]

	data, err := os.ReadFile("report.pdf")
	if err != nil {
		log.Fatal(err)
	}

	contents := []gaos_interactions.Content{
		gaos_interactions.NewContent(gaos_interactions.TextContent{
			Text: "Which pages contain tables?",
		}),
		gaos_interactions.NewContent(gaos_interactions.DocumentContent{
			Data:     genai.Ptr(base64.StdEncoding.EncodeToString(data)),
			MimeType: gaos_interactions.DocumentContentMimeTypeApplicationPdf.ToPointer(),
			// Skim the page images at low resolution.
			Resolution: gaos_interactions.MediaResolutionLow.ToPointer(),
			Processing: genai.Ptr(gaos_interactions.NewDocumentProcessing(
				gaos_interactions.NewDocumentMediaProcessing(gaos_interactions.DocumentStaticMediaProcessing{
					PageOptions: &gaos_interactions.PageProcessingOptions{
						ContentLayers: []gaos_interactions.PageProcessingOptionsContentLayer{
							gaos_interactions.PageProcessingOptionsContentLayerPageImage,
						},
					},
				}),
			)),
		}),
	}

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput(contents)),
	})

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
	// [END paths['/{api_version}/interactions'].post:document_resolution]
	checkInteraction(t, res)
}

func TestSample_api_version_interactions_post_document_office(t *testing.T) {
	// The samples read and write files relative to the working directory.
	t.Chdir(t.TempDir())

	// [START paths['/{api_version}/interactions'].post:document_office]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	// [setup]
	download("https://calibre-ebook.com/downloads/demos/demo.docx", "demo.docx")
	// [/setup]

	data, err := os.ReadFile("demo.docx")
	if err != nil {
		log.Fatal(err)
	}

	contents := []gaos_interactions.Content{
		gaos_interactions.NewContent(gaos_interactions.TextContent{
			Text: "Summarize the first page.",
		}),
		gaos_interactions.NewContent(gaos_interactions.DocumentContent{
			Data:     genai.Ptr(base64.StdEncoding.EncodeToString(data)),
			MimeType: gaos_interactions.DocumentContentMimeTypeApplicationVndOpenxmlformatsOfficedocumentWordprocessingmlDocument.ToPointer(),
			Processing: genai.Ptr(gaos_interactions.NewDocumentProcessing(
				gaos_interactions.NewDocumentMediaProcessing(gaos_interactions.DocumentStaticMediaProcessing{
					PageOptions: &gaos_interactions.PageProcessingOptions{
						StartPage: genai.Ptr(1),
						EndPage:   genai.Ptr(1),
					},
				}),
			)),
		}),
	}

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput(contents)),
	})

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
	// [END paths['/{api_version}/interactions'].post:document_office]
	checkInteraction(t, res)
}

func TestSample_api_version_interactions_post_document_spreadsheet(t *testing.T) {
	// The samples read and write files relative to the working directory.
	t.Chdir(t.TempDir())

	// [START paths['/{api_version}/interactions'].post:document_spreadsheet]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	// [setup]
	download("https://go.microsoft.com/fwlink/?LinkID=521962", "financials.xlsx")
	// [/setup]

	data, err := os.ReadFile("financials.xlsx")
	if err != nil {
		log.Fatal(err)
	}

	contents := []gaos_interactions.Content{
		gaos_interactions.NewContent(gaos_interactions.TextContent{
			Text: "Which country has the highest sales?",
		}),
		gaos_interactions.NewContent(gaos_interactions.DocumentContent{
			Data:     genai.Ptr(base64.StdEncoding.EncodeToString(data)),
			MimeType: gaos_interactions.DocumentContentMimeTypeApplicationVndOpenxmlformatsOfficedocumentSpreadsheetmlSheet.ToPointer(),
			Processing: genai.Ptr(gaos_interactions.NewDocumentProcessing(
				gaos_interactions.NewDocumentMediaProcessing(gaos_interactions.DocumentStaticMediaProcessing{
					SpreadsheetOptions: &gaos_interactions.SpreadsheetProcessingOptions{
						SheetIndex:   genai.Ptr(1),
						VisibleCells: genai.Ptr("A1:P50"),
						ContentLayers: []gaos_interactions.SpreadsheetProcessingOptionsContentLayer{
							gaos_interactions.SpreadsheetProcessingOptionsContentLayerData,
							gaos_interactions.SpreadsheetProcessingOptionsContentLayerFormulas,
						},
					},
				}),
			)),
		}),
	}

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput(contents)),
	})

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
	// [END paths['/{api_version}/interactions'].post:document_spreadsheet]
	checkInteraction(t, res)
}

func TestSample_api_version_interactions_post_long_decode_background(t *testing.T) {
	// [START paths['/{api_version}/interactions'].post:long_decode_background]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model:      gaos_interactions.Model("gemini-4-hydrogen"),
		Input:      genai.Ptr(gaos_interactions.NewInteractionsInput("Write a detailed proof that there are infinitely many prime numbers.")),
		Background: genai.Ptr(true),
		GenerationConfig: &gaos_interactions.GenerationConfig{
			MaxOutputTokens: genai.Ptr(262144),
			ThinkingLevel:   gaos_interactions.ThinkingLevelHigh.ToPointer(),
		},
	})

	created, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}
	interaction := created.Interaction
	for interaction != nil && (interaction.Status == gaos_interactions.InteractionStatusInProgress || interaction.Status == gaos_interactions.InteractionStatusQueued) {
		time.Sleep(5 * time.Second)
		polled, err := client.Interactions.Get(ctx, operations.GetInteractionByIDRequest{ID: *interaction.ID})
		if err != nil {
			log.Fatal(err)
		}
		interaction = polled.Interaction
	}

	if interaction != nil {
		for _, step := range interaction.Steps {
			if step.ModelOutputStep != nil {
				for _, content := range step.ModelOutputStep.Content {
					if content.TextContent != nil {
						fmt.Print(content.TextContent.Text)
					}
				}
			}
		}
		fmt.Println()
	}
	// [END paths['/{api_version}/interactions'].post:long_decode_background]
	if interaction == nil {
		t.Fatal("no interaction in response")
	}
	if got := interaction.Status; got != gaos_interactions.InteractionStatusCompleted {
		t.Errorf("status = %q, want %q", got, gaos_interactions.InteractionStatusCompleted)
	}
	if len(interaction.Steps) == 0 {
		t.Error("expected non-empty steps")
	}
}

func TestSample_api_version_interactions_post_automatic_continuation(t *testing.T) {
	// [START paths['/{api_version}/interactions'].post:automatic_continuation]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput("Write a detailed proof that there are infinitely many prime numbers.")),
		GenerationConfig: &gaos_interactions.GenerationConfig{
			MaxOutputTokens: genai.Ptr(262144),
			ThinkingLevel:   gaos_interactions.ThinkingLevelHigh.ToPointer(),
		},
	})

	res, err := client.Interactions.Create(
		ctx,
		operations.CreateInteractionRequest{Body: body},
		operations.WithAutomaticContinuation(true),
	)
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
	// [END paths['/{api_version}/interactions'].post:automatic_continuation]
	checkInteraction(t, res)
}

func TestSample_api_version_interactions_post_continuation(t *testing.T) {
	// [START paths['/{api_version}/interactions'].post:continuation]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	genCfg := &gaos_interactions.GenerationConfig{
		MaxOutputTokens: genai.Ptr(262144),
		ThinkingLevel:   gaos_interactions.ThinkingLevelHigh.ToPointer(),
	}
	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model:            gaos_interactions.Model("gemini-4-hydrogen"),
		Input:            genai.Ptr(gaos_interactions.NewInteractionsInput("Write a detailed proof that there are infinitely many prime numbers.")),
		GenerationConfig: genCfg,
	})

	res, err := client.Interactions.Create(
		ctx,
		operations.CreateInteractionRequest{Body: body},
		operations.WithAutomaticContinuation(false),
	)
	if err != nil {
		log.Fatal(err)
	}

	var text string
	if res.Interaction != nil && res.Interaction.OutputText != nil {
		text += *res.Interaction.OutputText
	}

	for res.Interaction != nil &&
		res.Interaction.Status == gaos_interactions.InteractionStatusRequiresContinuation &&
		res.Interaction.ContinuationToken != nil {
		nextBody := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
			Model:                 gaos_interactions.Model("gemini-4-hydrogen"),
			PreviousInteractionID: res.Interaction.ID,
			ContinuationToken:     res.Interaction.ContinuationToken,
			GenerationConfig:      genCfg,
		})
		res, err = client.Interactions.Create(
			ctx,
			operations.CreateInteractionRequest{Body: nextBody},
			operations.WithAutomaticContinuation(false),
		)
		if err != nil {
			log.Fatal(err)
		}
		if res.Interaction != nil && res.Interaction.OutputText != nil {
			text += *res.Interaction.OutputText
		}
	}

	fmt.Println(text)
	// [END paths['/{api_version}/interactions'].post:continuation]
	if res.Interaction == nil {
		t.Fatal("no interaction in response")
	}
	if got := res.Interaction.Status; got != gaos_interactions.InteractionStatusCompleted {
		t.Errorf("status = %q, want %q", got, gaos_interactions.InteractionStatusCompleted)
	}
	if text == "" {
		t.Error("accumulated output text is empty")
	}
}

func TestSample_schema_ToolSearch_tool_search(t *testing.T) {
	// [START components.schemas.ToolSearch:tool_search]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	tools := []gaos_interactions.Tool{
		gaos_interactions.NewTool(gaos_interactions.ToolSearch{}),
		gaos_interactions.NewTool(gaos_interactions.Function{
			Name:         genai.Ptr("convert_currency"),
			Description:  genai.Ptr("Convert an amount from one currency to another."),
			DeferLoading: genai.Ptr(true),
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"amount": map[string]any{"type": "number"},
					"to":     map[string]any{"type": "string"},
				},
				"required": []string{"amount", "to"},
			},
		}),
	}

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput("Convert 100 USD to EUR.")),
		Tools: tools,
	})

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil {
		for _, step := range res.Interaction.Steps {
			fmt.Println(step.Type)
		}
	}
	// [END components.schemas.ToolSearch:tool_search]
	if res.Interaction == nil {
		t.Fatal("no interaction in response")
	}
	if len(res.Interaction.Steps) == 0 {
		t.Error("expected non-empty steps")
	}
}

func TestSample_api_version_interactions_post_tool_search(t *testing.T) {
	// [START paths['/{api_version}/interactions'].post:tool_search]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	tools := []gaos_interactions.Tool{
		gaos_interactions.NewTool(gaos_interactions.ToolSearch{}),
		gaos_interactions.NewTool(gaos_interactions.Function{
			Name:         genai.Ptr("convert_currency"),
			Description:  genai.Ptr("Convert an amount from one currency to another."),
			DeferLoading: genai.Ptr(true),
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"amount": map[string]any{"type": "number"},
					"to":     map[string]any{"type": "string"},
				},
				"required": []string{"amount", "to"},
			},
		}),
		gaos_interactions.NewTool(gaos_interactions.MCPServer{
			Name:         genai.Ptr("weather_service"),
			URL:          genai.Ptr("https://gemini-api-demos.uc.r.appspot.com/mcp"),
			DeferLoading: genai.Ptr(true),
		}),
	}

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-hydrogen"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput("Check the temperature in London and convert 100 USD to EUR.")),
		Tools: tools,
	})

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil {
		for _, step := range res.Interaction.Steps {
			fmt.Println(step.Type)
		}
	}
	// [END paths['/{api_version}/interactions'].post:tool_search]
	if res.Interaction == nil {
		t.Fatal("no interaction in response")
	}
	if len(res.Interaction.Steps) == 0 {
		t.Error("expected non-empty steps")
	}
}

func TestSample_api_version_interactions_post_thinking(t *testing.T) {
	// [START paths['/{api_version}/interactions'].post:thinking]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-4-neon"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput("Audit a distributed payment retry queue for race conditions and summarize the lock acquisition invariants.")),
		GenerationConfig: &gaos_interactions.GenerationConfig{
			ThinkingLevel:     gaos_interactions.ThinkingLevelXhigh.ToPointer(),
			ThinkingSummaries: gaos_interactions.ThinkingSummariesAuto.ToPointer(),
		},
	})

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil {
		for _, step := range res.Interaction.Steps {
			if step.ThoughtStep != nil {
				for _, part := range step.ThoughtStep.Summary {
					if part.TextContent != nil {
						fmt.Println(part.TextContent.Text)
					}
				}
			}
		}
		if res.Interaction.OutputText != nil {
			fmt.Println(*res.Interaction.OutputText)
		}
	}
	// [END paths['/{api_version}/interactions'].post:thinking]
	checkInteraction(t, res)
}

func TestSample_api_version_interactions_post_antigravity_model(t *testing.T) {
	// [START paths['/{api_version}/interactions'].post:antigravity_model]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateAgentInteraction{
		Agent:       gaos_interactions.AgentOption("antigravity-preview-09-2026"),
		Input:       genai.Ptr(gaos_interactions.NewInteractionsInput("Summarize the key differences between functional and object-oriented programming.")),
		Environment: genai.Ptr(gaos_interactions.NewCreateAgentInteractionEnvironment("remote")),
		AgentConfig: genai.Ptr(gaos_interactions.NewCreateAgentInteractionAgentConfig(gaos_interactions.AntigravityAgentConfig{
			Model: genai.Ptr("gemini-4-carbon"),
		})),
	})

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
	// [END paths['/{api_version}/interactions'].post:antigravity_model]
	checkInteraction(t, res)
}

func TestSample_api_version_interactions_post_image_generation(t *testing.T) {
	t.Chdir(t.TempDir())

	// [START paths['/{api_version}/interactions'].post:image_generation]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-nano-banana-3"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput("Create a picture of a nano banana dish in a fancy restaurant with a Gemini theme.")),
	})

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputImage != nil && res.Interaction.OutputImage.Data != nil {
		imageBytes, err := base64.StdEncoding.DecodeString(*res.Interaction.OutputImage.Data)
		if err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile("generated_image.png", imageBytes, 0644); err != nil {
			log.Fatal(err)
		}
	}
	// [END paths['/{api_version}/interactions'].post:image_generation]
	if res.Interaction == nil {
		t.Fatal("no interaction in response")
	}
	if got := res.Interaction.Status; got != gaos_interactions.InteractionStatusCompleted {
		t.Errorf("status = %q, want %q", got, gaos_interactions.InteractionStatusCompleted)
	}
	if res.Interaction.OutputImage == nil || res.Interaction.OutputImage.Data == nil {
		t.Error("expected output image data")
	}
}

func TestSample_api_version_interactions_post_speech_generation(t *testing.T) {
	t.Chdir(t.TempDir())

	// [START paths['/{api_version}/interactions'].post:speech_generation]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	steps := []gaos_interactions.Step{
		gaos_interactions.NewStep(gaos_interactions.UserInputStep{
			Content: []gaos_interactions.Content{
				gaos_interactions.NewContent(gaos_interactions.TextContent{
					Text: "Have a wonderful day!",
					Annotations: []gaos_interactions.Annotation{
						gaos_interactions.NewAnnotation(gaos_interactions.SpeechAnnotation{
							Style: genai.Ptr("cheerful and friendly"),
						}),
					},
				}),
			},
		}),
	}
	respFormat := gaos_interactions.NewCreateModelInteractionResponseFormat(
		gaos_interactions.NewResponseFormat(gaos_interactions.AudioResponseFormat{}),
	)
	speechCfg := gaos_interactions.NewSpeechConfigUnion([]gaos_interactions.SpeechConfig{
		{Voice: genai.Ptr("Kore")},
	})

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model:          gaos_interactions.Model("gemini-3.8-flash-tts"),
		Input:          genai.Ptr(gaos_interactions.NewInteractionsInput(steps)),
		ResponseFormat: &respFormat,
		GenerationConfig: &gaos_interactions.GenerationConfig{
			SpeechConfig: &speechCfg,
		},
	})

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputAudio != nil && res.Interaction.OutputAudio.Data != nil {
		audioBytes, err := base64.StdEncoding.DecodeString(*res.Interaction.OutputAudio.Data)
		if err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile("out.wav", audioBytes, 0644); err != nil {
			log.Fatal(err)
		}
	}
	// [END paths['/{api_version}/interactions'].post:speech_generation]
	if res.Interaction == nil {
		t.Fatal("no interaction in response")
	}
	if got := res.Interaction.Status; got != gaos_interactions.InteractionStatusCompleted {
		t.Errorf("status = %q, want %q", got, gaos_interactions.InteractionStatusCompleted)
	}
	if res.Interaction.OutputAudio == nil || res.Interaction.OutputAudio.Data == nil {
		t.Error("expected output audio data")
	}
}

func TestSample_api_version_interactions_post_video_generation(t *testing.T) {
	t.Chdir(t.TempDir())

	// [START paths['/{api_version}/interactions'].post:video_generation]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatal(err)
	}

	body := operations.NewCreateInteractionRequestBody(gaos_interactions.CreateModelInteraction{
		Model: gaos_interactions.Model("gemini-omni-1.2-flash"),
		Input: genai.Ptr(gaos_interactions.NewInteractionsInput("A marble rolling fast on a chain reaction style track, continuous smooth shot.")),
	})

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputVideo != nil && res.Interaction.OutputVideo.Data != nil {
		videoBytes, err := base64.StdEncoding.DecodeString(*res.Interaction.OutputVideo.Data)
		if err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile("marble.mp4", videoBytes, 0644); err != nil {
			log.Fatal(err)
		}
	}
	// [END paths['/{api_version}/interactions'].post:video_generation]
	if res.Interaction == nil {
		t.Fatal("no interaction in response")
	}
	if got := res.Interaction.Status; got != gaos_interactions.InteractionStatusCompleted {
		t.Errorf("status = %q, want %q", got, gaos_interactions.InteractionStatusCompleted)
	}
	if res.Interaction.OutputVideo == nil || res.Interaction.OutputVideo.Data == nil {
		t.Error("expected output video data")
	}
}
