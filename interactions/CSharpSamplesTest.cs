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

#nullable enable

using System;
using System.Collections.Generic;
using System.IO;
using System.Net.Http;
using System.Text;
using System.Text.Json;
using System.Threading.Tasks;
using Google.GenAI;
using Google.GenAI.Interactions.Models.Agents;
using Google.GenAI.Interactions.Models.Environments;
using Google.GenAI.Interactions.Models.Interactions;
using Google.GenAI.Interactions.Models.Triggers;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using HttpOptions = Google.GenAI.Types.HttpOptions;

namespace Google.GenAI.Examples.Interactions;

[TestClass]
public class CSharpSamplesTest
{
    [TestMethod]
    public async Task TestApiVersionAgentsGetList()
    {
        // [START paths['/{api_version}/agents'].get:list]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });
        var response = await client.Agents.ListAsync();
        foreach (var agent in response.AgentListResponse?.Agents ?? [])
        {
            Console.WriteLine(agent.Id);
        }
        // [END paths['/{api_version}/agents'].get:list]
    }

    [TestMethod]
    public async Task TestApiVersionAgentsPostCreate()
    {
        // [START paths['/{api_version}/agents'].post:create]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });
        var agentId = $"research-assistant-{Guid.NewGuid().ToString("N")[..8]}";
        var response = await client.Agents.CreateAsync(new Agent
        {
            Id = agentId,
            BaseAgent = "antigravity-preview-09-2026",
            Description = "A helpful research assistant.",
            SystemInstruction = "You are a helpful research assistant.",
            BaseEnvironment = "remote",
            Tools = [new GoogleSearch()],
        });
        Console.WriteLine(response.Agent?.Id);

        // [cleanup]
        await client.Agents.DeleteAsync(agentId);
        // [/cleanup]
        // [END paths['/{api_version}/agents'].post:create]
    }

    [TestMethod]
    public async Task TestApiVersionAgentsPostWithSources()
    {
        // [START paths['/{api_version}/agents'].post:with_sources]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });
        var agentId = $"data-analyst-{Guid.NewGuid().ToString("N")[..8]}";
        var response = await client.Agents.CreateAsync(new Agent
        {
            Id = agentId,
            BaseAgent = "antigravity-preview-09-2026",
            SystemInstruction = "You are a data analyst. Always include visualizations and export results as PDF.",
            BaseEnvironment = new EnvironmentConfig
            {
                Sources =
                [
                    new Source
                    {
                        Type = SourceType.Inline,
                        Target = ".agents/AGENTS.md",
                        Content = "Always use matplotlib for charts. Include a summary table in every report.",
                    },
                    new Source
                    {
                        Type = SourceType.Repository,
                        SourceValue = "https://github.com/my-org/analysis-templates",
                        Target = "/workspace/templates",
                    },
                ],
            },
        });
        Console.WriteLine($"Created agent: {response.Agent?.Id}");

        // [cleanup]
        await client.Agents.DeleteAsync(agentId);
        // [/cleanup]
        // [END paths['/{api_version}/agents'].post:with_sources]
    }

    [TestMethod]
    public async Task TestApiVersionAgentsPostForkFromEnv()
    {
        // [START paths['/{api_version}/agents'].post:fork_from_env]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });

        // Step 1: Set up the environment interactively.
        var interactionResponse = await client.Interactions.CreateAsync(new CreateAgentInteraction
        {
            Agent = "antigravity-preview-09-2026",
            Input = "Write a basic Hello World template to /workspace/template.py.",
            Environment = "remote",
        });
        var envId = interactionResponse.Interaction?.EnvironmentId
            ?? throw new InvalidOperationException("No environment ID returned.");

        // Step 2: Fork that environment into a named agent.
        var agentId = $"my-data-analyst-{Guid.NewGuid().ToString("N")[..8]}";
        var agentResponse = await client.Agents.CreateAsync(new Agent
        {
            Id = agentId,
            BaseAgent = "antigravity-preview-09-2026",
            SystemInstruction = "You are a data analyst. Use the template at /workspace/template.py for all reports.",
            BaseEnvironment = envId,
        });
        Console.WriteLine($"Forked agent: {agentResponse.Agent?.Id}");

        // [cleanup]
        await client.Agents.DeleteAsync(agentId);
        // [/cleanup]
        // [END paths['/{api_version}/agents'].post:fork_from_env]
    }

    [TestMethod]
    public async Task TestApiVersionAgentsIdDeleteDelete()
    {
        // [START paths['/{api_version}/agents/{id}'].delete:delete]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });

        // [setup]
        var agentId = $"delete-test-{Guid.NewGuid().ToString("N")[..8]}";
        await client.Agents.CreateAsync(new Agent
        {
            Id = agentId,
            BaseAgent = "antigravity-preview-09-2026",
            Description = "Temporary agent for deletion.",
            BaseEnvironment = "remote",
        });
        // [/setup]

        await client.Agents.DeleteAsync(agentId);
        Console.WriteLine("Agent deleted successfully.");
        // [END paths['/{api_version}/agents/{id}'].delete:delete]
    }

    [TestMethod]
    public async Task TestApiVersionAgentsIdGetGet()
    {
        // [START paths['/{api_version}/agents/{id}'].get:get]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });

        // [setup]
        var agentId = $"test-agent-{Guid.NewGuid().ToString("N")[..8]}";
        await client.Agents.CreateAsync(new Agent
        {
            Id = agentId,
            BaseAgent = "antigravity-preview-09-2026",
            Description = "A test agent.",
            BaseEnvironment = "remote",
        });
        // [/setup]

        var response = await client.Agents.GetAsync(agentId);
        Console.WriteLine(response.Agent?.Id);

        // [cleanup]
        await client.Agents.DeleteAsync(agentId);
        // [/cleanup]
        // [END paths['/{api_version}/agents/{id}'].get:get]
    }

    [TestMethod]
    public async Task TestApiVersionEnvironmentsGetList()
    {
        // [START paths['/{api_version}/environments'].get:list]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });
        var response = await client.Environments.ListEnvironmentsAsync();
        foreach (var environment in response.ListEnvironmentsResponseValue?.Environments ?? [])
        {
            Console.WriteLine(environment.Id);
        }
        // [END paths['/{api_version}/environments'].get:list]
    }

    [TestMethod]
    public async Task TestApiVersionEnvironmentsPostCreate()
    {
        // [START paths['/{api_version}/environments'].post:create]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });
        var response = await client.Environments.CreateEnvironmentAsync(new CreateEnvironmentRequest
        {
            Sources =
            [
                new Source
                {
                    Type = SourceType.Inline,
                    Target = "main.py",
                    Content = "print('Hello, World!')",
                },
            ],
        });
        var envId = response.EnvironmentResource?.Id;
        Console.WriteLine(envId);

        // [cleanup]
        if (!string.IsNullOrEmpty(envId))
        {
            await client.Environments.DeleteEnvironmentAsync(envId);
        }
        // [/cleanup]
        // [END paths['/{api_version}/environments'].post:create]
    }

    [TestMethod]
    public async Task TestApiVersionEnvironmentsPostCopy()
    {
        // [START paths['/{api_version}/environments'].post:copy]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });

        // [setup]
        var sourceRes = await client.Environments.CreateEnvironmentAsync(new CreateEnvironmentRequest
        {
            Sources =
            [
                new Source
                {
                    Type = SourceType.Inline,
                    Target = "main.py",
                    Content = "print('Hello')",
                },
            ],
        });
        var sourceEnvId = sourceRes.EnvironmentResource?.Id
            ?? throw new InvalidOperationException("Missing source environment ID.");
        // [/setup]

        var response = await client.Environments.CreateEnvironmentAsync(new CreateEnvironmentRequest
        {
            FromEnvironment = sourceEnvId,
        });
        var envId = response.EnvironmentResource?.Id;
        Console.WriteLine(envId);

        // [cleanup]
        if (!string.IsNullOrEmpty(envId))
        {
            await client.Environments.DeleteEnvironmentAsync(envId);
        }
        await client.Environments.DeleteEnvironmentAsync(sourceEnvId);
        // [/cleanup]
        // [END paths['/{api_version}/environments'].post:copy]
    }

    [TestMethod]
    public async Task TestApiVersionEnvironmentsEnvironmentFilesPathGetListFiles()
    {
        // [START paths['/{api_version}/environments/{environment}/files/{path}'].get:list_files]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });

        // [setup]
        var created = await client.Environments.CreateEnvironmentAsync(new CreateEnvironmentRequest
        {
            Sources =
            [
                new Source
                {
                    Type = SourceType.Inline,
                    Target = "src/main.py",
                    Content = "print('Hello')",
                },
            ],
        });
        var envId = created.EnvironmentResource?.Id
            ?? throw new InvalidOperationException("Missing environment ID.");
        // [/setup]

        var response = await client.Environments.Files.ListAsync(
            envId,
            new() { Path = "src" });
        foreach (var file in response.GetEnvironmentFilesResponseValue?.Files ?? [])
        {
            Console.WriteLine($"{file.Name} {file.Type} {file.SizeBytes}");
        }

        // [cleanup]
        await client.Environments.DeleteEnvironmentAsync(envId);
        // [/cleanup]
        // [END paths['/{api_version}/environments/{environment}/files/{path}'].get:list_files]
    }

    [TestMethod]
    public async Task TestApiVersionEnvironmentsEnvironmentFilesPathGetGetFile()
    {
        // [START paths['/{api_version}/environments/{environment}/files/{path}'].get:get_file]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });

        // [setup]
        var created = await client.Environments.CreateEnvironmentAsync(new CreateEnvironmentRequest
        {
            Sources =
            [
                new Source
                {
                    Type = SourceType.Inline,
                    Target = "main.py",
                    Content = "print('Hello')",
                },
            ],
        });
        var envId = created.EnvironmentResource?.Id
            ?? throw new InvalidOperationException("Missing environment ID.");
        // [/setup]

        var response = await client.Environments.Files.ListAsync(
            envId,
            new() { Path = "main.py" });
        foreach (var file in response.GetEnvironmentFilesResponseValue?.Files ?? [])
        {
            Console.WriteLine($"{file.Name} {file.SizeBytes}");
        }

        // [cleanup]
        await client.Environments.DeleteEnvironmentAsync(envId);
        // [/cleanup]
        // [END paths['/{api_version}/environments/{environment}/files/{path}'].get:get_file]
    }

    [TestMethod]
    public async Task TestApiVersionEnvironmentsEnvironmentFilesPathGetDownloadFile()
    {
        // [START paths['/{api_version}/environments/{environment}/files/{path}'].get:download_file]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });

        // [setup]
        var created = await client.Environments.CreateEnvironmentAsync(new CreateEnvironmentRequest
        {
            Sources =
            [
                new Source
                {
                    Type = SourceType.Inline,
                    Target = "src/main.py",
                    Content = "print('Hello')",
                },
            ],
        });
        var envId = created.EnvironmentResource?.Id
            ?? throw new InvalidOperationException("Missing environment ID.");
        // [/setup]

        byte[] content = await client.Environments.Files.DownloadAsync(envId, "src/main.py");
        Console.WriteLine(Encoding.UTF8.GetString(content));

        // [cleanup]
        await client.Environments.DeleteEnvironmentAsync(envId);
        // [/cleanup]
        // [END paths['/{api_version}/environments/{environment}/files/{path}'].get:download_file]
    }

    [TestMethod]
    public async Task TestApiVersionEnvironmentsIdDeleteDelete()
    {
        // [START paths['/{api_version}/environments/{id}'].delete:delete]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });

        // [setup]
        var created = await client.Environments.CreateEnvironmentAsync(new CreateEnvironmentRequest
        {
            Sources =
            [
                new Source
                {
                    Type = SourceType.Inline,
                    Target = "main.py",
                    Content = "print('Hello')",
                },
            ],
        });
        var envId = created.EnvironmentResource?.Id
            ?? throw new InvalidOperationException("Missing environment ID.");
        // [/setup]

        await client.Environments.DeleteEnvironmentAsync(envId);
        Console.WriteLine("Environment deleted successfully.");
        // [END paths['/{api_version}/environments/{id}'].delete:delete]
    }

    [TestMethod]
    public async Task TestApiVersionEnvironmentsIdGetGet()
    {
        // [START paths['/{api_version}/environments/{id}'].get:get]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });

        // [setup]
        var created = await client.Environments.CreateEnvironmentAsync(new CreateEnvironmentRequest
        {
            Sources =
            [
                new Source
                {
                    Type = SourceType.Inline,
                    Target = "main.py",
                    Content = "print('Hello')",
                },
            ],
        });
        var envId = created.EnvironmentResource?.Id
            ?? throw new InvalidOperationException("Missing environment ID.");
        // [/setup]

        var response = await client.Environments.GetEnvironmentAsync(envId);
        Console.WriteLine(response.EnvironmentResource?.Id);

        // [cleanup]
        await client.Environments.DeleteEnvironmentAsync(envId);
        // [/cleanup]
        // [END paths['/{api_version}/environments/{id}'].get:get]
    }

    [TestMethod]
    public async Task TestApiVersionInteractionsPostSimple()
    {
        // [START paths['/{api_version}/interactions'].post:simple]
        var client = new Client();
        var response = await client.Interactions.CreateAsync(new CreateModelInteraction
        {
            Model = "gemini-4-hydrogen",
            Input = "Hello, how are you?",
        });
        Console.WriteLine(response.Interaction?.OutputText);
        // [END paths['/{api_version}/interactions'].post:simple]
    }

    [TestMethod]
    public async Task TestApiVersionInteractionsPostMultiTurn()
    {
        // [START paths['/{api_version}/interactions'].post:multi_turn]
        var client = new Client();
        List<Step> history =
        [
            new UserInputStep
            {
                Content = [new TextContent { Text = "Hello!" }],
            },
            new ModelOutputStep
            {
                Content = [new TextContent { Text = "Hi there! How can I help you today?" }],
            },
            new UserInputStep
            {
                Content = [new TextContent { Text = "What is the capital of France?" }],
            },
        ];

        var response = await client.Interactions.CreateAsync(new CreateModelInteraction
        {
            Model = "gemini-4-hydrogen",
            Input = history,
        });
        Console.WriteLine(response.Interaction?.OutputText);
        // [END paths['/{api_version}/interactions'].post:multi_turn]
    }

    [TestMethod]
    public async Task TestApiVersionInteractionsPostMultimodalImage()
    {
        // [START paths['/{api_version}/interactions'].post:multimodal_image]
        var client = new Client();
        var imageData = "BASE64_ENCODED_IMAGE";

        // [setup]
        imageData = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==";
        // [/setup]

        List<Content> contents =
        [
            new TextContent { Text = "What is in this picture?" },
            new ImageContent
            {
                Data = imageData,
                MimeType = ImageContentMimeType.ImagePng,
            },
        ];

        var response = await client.Interactions.CreateAsync(new CreateModelInteraction
        {
            Model = "gemini-4-hydrogen",
            Input = contents,
        });
        Console.WriteLine(response.Interaction?.OutputText);
        // [END paths['/{api_version}/interactions'].post:multimodal_image]
    }

    [TestMethod]
    public async Task TestApiVersionInteractionsPostFunctionCalling()
    {
        // [START paths['/{api_version}/interactions'].post:function_calling]
        var client = new Client();
        var function = new Function
        {
            Name = "get_weather",
            Description = "Get the current weather in a given location",
            Parameters = new Dictionary<string, object>
            {
                ["type"] = "object",
                ["properties"] = new Dictionary<string, object>
                {
                    ["location"] = new Dictionary<string, object>
                    {
                        ["type"] = "string",
                        ["description"] = "The city and state, e.g. San Francisco, CA",
                    },
                },
                ["required"] = new[] { "location" },
            },
        };

        var response = await client.Interactions.CreateAsync(new CreateModelInteraction
        {
            Model = "gemini-4-hydrogen",
            Input = "What is the weather like in Boston, MA?",
            Tools = [function],
        });

        foreach (var step in response.Interaction?.Steps ?? [])
        {
            if (step.FunctionCallStep is { } call)
            {
                Console.WriteLine($"Function Call: {call.Name}");
                Console.WriteLine($"Arguments: {JsonSerializer.Serialize(call.Arguments)}");
            }
        }
        // [END paths['/{api_version}/interactions'].post:function_calling]
    }

    [TestMethod]
    public async Task TestApiVersionInteractionsPostDeepResearch()
    {
        // [START paths['/{api_version}/interactions'].post:deep_research]
        var client = new Client();
        var response = await client.Interactions.CreateAsync(new CreateAgentInteraction
        {
            Agent = "deep-research-preview-04-2026",
            Input = "find a cure to cancer",
            Background = true,
        });
        Console.WriteLine(response.Interaction?.Status.Value);
        // [END paths['/{api_version}/interactions'].post:deep_research]
    }

    [TestMethod]
    public async Task TestApiVersionInteractionsPostAntigravity()
    {
        // [START paths['/{api_version}/interactions'].post:antigravity]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });
        var response = await client.Interactions.CreateAsync(new CreateAgentInteraction
        {
            Agent = "antigravity-preview-09-2026",
            Input = "Read Hacker News, summarize the top 5 stories, and save results as a markdown file.",
            Environment = "remote",
        });
        Console.WriteLine(response.Interaction?.OutputText);
        // [END paths['/{api_version}/interactions'].post:antigravity]
    }

    [TestMethod]
    public async Task TestApiVersionInteractionsPostReuseEnv()
    {
        // [START paths['/{api_version}/interactions'].post:reuse_env]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });

        // Step 1: Create an interaction with a fresh remote environment.
        var interaction1 = await client.Interactions.CreateAsync(new CreateAgentInteraction
        {
            Agent = "antigravity-preview-09-2026",
            Input = "Write a hello world script at /workspace/hello.py.",
            Environment = "remote",
        });
        var envId = interaction1.Interaction?.EnvironmentId
            ?? throw new InvalidOperationException("No environment ID returned.");
        Console.WriteLine($"Environment ID: {envId}");

        // Step 2: Reuse the same environment in a follow-up interaction.
        var interaction2 = await client.Interactions.CreateAsync(new CreateAgentInteraction
        {
            Agent = "antigravity-preview-09-2026",
            Input = "Modify the script to accept a name argument and greet the user.",
            Environment = envId,
            PreviousInteractionId = interaction1.Interaction?.Id,
        });
        Console.WriteLine(interaction2.Interaction?.OutputText);
        // [END paths['/{api_version}/interactions'].post:reuse_env]
    }

    [TestMethod]
    public async Task TestApiVersionInteractionsPostWithSources()
    {
        // [START paths['/{api_version}/interactions'].post:with_sources]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });
        var response = await client.Interactions.CreateAsync(new CreateAgentInteraction
        {
            Agent = "antigravity-preview-09-2026",
            Input = "List all files under /workspace and summarize what you find.",
            Environment = new EnvironmentConfig
            {
                Sources =
                [
                    new Source
                    {
                        Type = SourceType.Repository,
                        SourceValue = "https://github.com/octocat/Spoon-Knife",
                        Target = "/workspace/repo",
                    },
                    new Source
                    {
                        Type = SourceType.Inline,
                        Content = "Focus on Python files only.",
                        Target = "/workspace/notes.txt",
                    },
                ],
            },
        });
        Console.WriteLine(response.Interaction?.OutputText);
        // [END paths['/{api_version}/interactions'].post:with_sources]
    }

    [TestMethod]
    public async Task TestApiVersionInteractionsPostCustomAgent()
    {
        // [START paths['/{api_version}/interactions'].post:custom_agent]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });

        // Step 1: Create a custom agent.
        var agentId = $"code-reviewer-{Guid.NewGuid().ToString("N")[..8]}";
        await client.Agents.CreateAsync(new Agent
        {
            Id = agentId,
            BaseAgent = "antigravity-preview-09-2026",
            SystemInstruction = "You are a senior code reviewer. Check every file for bugs, style issues, and security vulnerabilities.",
            BaseEnvironment = new EnvironmentConfig
            {
                Sources =
                [
                    new Source
                    {
                        Type = SourceType.Repository,
                        SourceValue = "https://github.com/octocat/Spoon-Knife",
                        Target = "/workspace/repo",
                    },
                ],
            },
        });

        // Step 2: Use the custom agent.
        var response = await client.Interactions.CreateAsync(new CreateAgentInteraction
        {
            Agent = agentId,
            Input = "Review the latest changes in /workspace/repo/src and file a summary.",
            Environment = "remote",
        });
        Console.WriteLine(response.Interaction?.OutputText);

        // [cleanup]
        await client.Agents.DeleteAsync(agentId);
        // [/cleanup]
        // [END paths['/{api_version}/interactions'].post:custom_agent]
    }

    [TestMethod]
    public async Task TestApiVersionInteractionsIdDeleteDelete()
    {
        // [START paths['/{api_version}/interactions/{id}'].delete:delete]
        var client = new Client();

        // [setup]
        var created = await client.Interactions.CreateAsync(new CreateModelInteraction
        {
            Model = "gemini-4-hydrogen",
            Input = "Hello",
        });
        var interactionId = created.Interaction?.Id
            ?? throw new InvalidOperationException("No interaction ID returned.");
        // [/setup]

        await client.Interactions.DeleteAsync(interactionId);
        Console.WriteLine("Interaction deleted successfully.");
        // [END paths['/{api_version}/interactions/{id}'].delete:delete]
    }

    [TestMethod]
    public async Task TestApiVersionInteractionsIdGetGet()
    {
        // [START paths['/{api_version}/interactions/{id}'].get:get]
        var client = new Client();

        // [setup]
        var created = await client.Interactions.CreateAsync(new CreateModelInteraction
        {
            Model = "gemini-4-hydrogen",
            Input = "Say hello.",
        });
        var interactionId = created.Interaction?.Id
            ?? throw new InvalidOperationException("No interaction ID returned.");
        // [/setup]

        var response = await client.Interactions.GetAsync(interactionId);
        Console.WriteLine(response.Interaction?.Status.Value);
        // [END paths['/{api_version}/interactions/{id}'].get:get]
    }

    [TestMethod]
    public async Task TestApiVersionInteractionsIdCancelPostCancel()
    {
        // [START paths['/{api_version}/interactions/{id}/cancel'].post:cancel]
        var client = new Client();

        // Start a background interaction so it stays in-progress.
        var created = await client.Interactions.CreateAsync(new CreateModelInteraction
        {
            Model = "gemini-4-hydrogen",
            Input = "Write a long essay about the history of computing.",
            Tools = [new ComputerUse()],
            Background = true,
        });
        var interactionId = created.Interaction?.Id
            ?? throw new InvalidOperationException("No interaction ID returned.");

        // Cancel the in-progress interaction.
        var response = await client.Interactions.CancelAsync(interactionId);
        Console.WriteLine(response.Interaction?.Status.Value);
        // [END paths['/{api_version}/interactions/{id}/cancel'].post:cancel]
    }

    [TestMethod]
    public async Task TestSchemaCodeExecutionCodeExecution()
    {
        // [START components.schemas.CodeExecution:code_execution]
        var client = new Client();
        var response = await client.Interactions.CreateAsync(new CreateModelInteraction
        {
            Model = "gemini-4-hydrogen",
            Tools = [new CodeExecution()],
            Input = "Calculate the first 10 Fibonacci numbers",
        });
        Console.WriteLine(response.Interaction?.OutputText);
        // [END components.schemas.CodeExecution:code_execution]
    }

    [TestMethod]
    public async Task TestSchemaComputerUseComputerUse()
    {
        // [START components.schemas.ComputerUse:computer_use]
        var client = new Client();
        var response = await client.Interactions.CreateAsync(new CreateModelInteraction
        {
            Model = "gemini-4-hydrogen",
            Tools = [new ComputerUse()],
            Input = "Find a flight to Tokyo",
        });
        Console.WriteLine(response.Interaction?.OutputText);
        // [END components.schemas.ComputerUse:computer_use]
    }

    [TestMethod]
    public async Task TestSchemaFileSearchFileSearch()
    {
        // [START components.schemas.FileSearch:file_search]
        var client = new Client();
        var storeName = "fileSearchStores/my-file-search-store";

        // [setup]
        var apiKey = System.Environment.GetEnvironmentVariable("GEMINI_API_KEY")
            ?? System.Environment.GetEnvironmentVariable("GOOGLE_API_KEY");
        using var setupHttp = new HttpClient();
        using var createReq = new HttpRequestMessage(
            HttpMethod.Post,
            "https://generativelanguage.googleapis.com/v1beta/fileSearchStores")
        {
            Content = new StringContent("{}", Encoding.UTF8, "application/json"),
        };
        if (!string.IsNullOrEmpty(apiKey))
        {
            createReq.Headers.Add("x-goog-api-key", apiKey);
        }
        using var createResp = await setupHttp.SendAsync(createReq);
        createResp.EnsureSuccessStatusCode();
        using var doc = JsonDocument.Parse(await createResp.Content.ReadAsStringAsync());
        storeName = doc.RootElement.GetProperty("name").GetString() ?? storeName;
        // [/setup]

        var response = await client.Interactions.CreateAsync(new CreateModelInteraction
        {
            Model = "gemini-4-hydrogen",
            Tools = [new FileSearch { FileSearchStoreNames = [storeName] }],
            Input = "What documents are available?",
        });
        Console.WriteLine(response.Interaction?.OutputText);

        // [cleanup]
        using var deleteReq = new HttpRequestMessage(
            HttpMethod.Delete,
            $"https://generativelanguage.googleapis.com/v1beta/{storeName}");
        if (!string.IsNullOrEmpty(apiKey))
        {
            deleteReq.Headers.Add("x-goog-api-key", apiKey);
        }
        await setupHttp.SendAsync(deleteReq);
        // [/cleanup]
        // [END components.schemas.FileSearch:file_search]
    }

    [TestMethod]
    public async Task TestSchemaFunctionFunctionCalling()
    {
        // [START components.schemas.Function:function_calling]
        var client = new Client();
        var function = new Function
        {
            Name = "get_weather",
            Description = "Get the current weather in a given location",
            Parameters = new Dictionary<string, object>
            {
                ["type"] = "object",
                ["properties"] = new Dictionary<string, object>
                {
                    ["location"] = new Dictionary<string, object>
                    {
                        ["type"] = "string",
                        ["description"] = "The city and state, e.g. San Francisco, CA",
                    },
                },
                ["required"] = new[] { "location" },
            },
        };

        var response = await client.Interactions.CreateAsync(new CreateModelInteraction
        {
            Model = "gemini-4-hydrogen",
            Tools = [function],
            Input = "What is the weather like in Boston?",
        });

        foreach (var step in response.Interaction?.Steps ?? [])
        {
            if (step.FunctionCallStep is { } call)
            {
                Console.WriteLine($"Function Call: {call.Name}");
                Console.WriteLine($"Arguments: {JsonSerializer.Serialize(call.Arguments)}");
            }
        }
        // [END components.schemas.Function:function_calling]
    }

    [TestMethod]
    public async Task TestSchemaGoogleMapsGoogleMaps()
    {
        // [START components.schemas.GoogleMaps:google_maps]
        var client = new Client();
        var response = await client.Interactions.CreateAsync(new CreateModelInteraction
        {
            Model = "gemini-4-hydrogen",
            Tools = [new GoogleMaps { Latitude = 37.7749, Longitude = -122.4194 }],
            Input = "What is the best food near me?",
        });
        Console.WriteLine(response.Interaction?.OutputText);
        // [END components.schemas.GoogleMaps:google_maps]
    }

    [TestMethod]
    public async Task TestSchemaGoogleSearchGoogleSearch()
    {
        // [START components.schemas.GoogleSearch:google_search]
        var client = new Client();
        var response = await client.Interactions.CreateAsync(new CreateModelInteraction
        {
            Model = "gemini-4-hydrogen",
            Tools = [new GoogleSearch()],
            Input = "Who is the current president of France?",
        });
        Console.WriteLine(response.Interaction?.OutputText);
        // [END components.schemas.GoogleSearch:google_search]
    }

    [TestMethod]
    public async Task TestSchemaMcpServerMcpServer()
    {
        // [START components.schemas.McpServer:mcp_server]
        var client = new Client();
        var response = await client.Interactions.CreateAsync(new CreateModelInteraction
        {
            Model = "gemini-4-hydrogen",
            Tools =
            [
                new MCPServer
                {
                    Name = "weather_service",
                    Url = "https://gemini-api-demos.uc.r.appspot.com/mcp",
                },
            ],
            Input = "Today is 12-05-2025, what is the temperature today in London?",
        });
        Console.WriteLine(response.Interaction?.OutputText);
        // [END components.schemas.McpServer:mcp_server]
    }

    [TestMethod]
    public async Task TestSchemaUrlContextUrlContext()
    {
        // [START components.schemas.UrlContext:url_context]
        var client = new Client();
        var response = await client.Interactions.CreateAsync(new CreateModelInteraction
        {
            Model = "gemini-4-hydrogen",
            Tools = [new URLContext()],
            Input = "Summarize https://www.example.com",
        });
        Console.WriteLine(response.Interaction?.OutputText);
        // [END components.schemas.UrlContext:url_context]
    }

    [TestMethod]
    public async Task TestApiVersionTriggersPostCreate()
    {
        // [START paths['/{api_version}/triggers'].post:create]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });
        var response = await client.Triggers.CreateAsync(new TriggerCreateParams
        {
            Schedule = "0 9 * * *",
            TimeZone = "America/New_York",
            Interaction = new CreateAgentInteraction
            {
                Agent = "antigravity-preview-09-2026",
                Input = "Summarize top news stories.",
                Environment = "remote",
            },
        });
        var triggerId = response.Trigger?.Id;
        Console.WriteLine($"{triggerId} {response.Trigger?.Interaction?.Agent}");

        // [cleanup]
        if (!string.IsNullOrEmpty(triggerId))
        {
            await client.Triggers.DeleteAsync(triggerId);
        }
        // [/cleanup]
        // [END paths['/{api_version}/triggers'].post:create]
    }

    [TestMethod]
    public async Task TestApiVersionInteractionsPostDocument()
    {
        // [START paths['/{api_version}/interactions'].post:document]
        var client = new Client();
        var path = "report.pdf";

        // [setup]
        var tempDir = Path.Combine(Path.GetTempPath(), $"samples-{Guid.NewGuid():N}");
        Directory.CreateDirectory(tempDir);
        path = Path.Combine(tempDir, path);
        using (var httpClient = new HttpClient())
        {
            var bytes = await httpClient.GetByteArrayAsync("https://www.berkshirehathaway.com/letters/2023ltr.pdf");
            await File.WriteAllBytesAsync(path, bytes);
        }
        // [/setup]

        var data = Convert.ToBase64String(await File.ReadAllBytesAsync(path));
        List<Content> contents =
        [
            new TextContent { Text = "Summarize this document." },
            new DocumentContent
            {
                Data = data,
                MimeType = DocumentContentMimeType.ApplicationPdf,
            },
        ];

        var response = await client.Interactions.CreateAsync(new CreateModelInteraction
        {
            Model = "gemini-4-hydrogen",
            Input = contents,
        });
        Console.WriteLine(response.Interaction?.OutputText);

        // [cleanup]
        Directory.Delete(tempDir, recursive: true);
        // [/cleanup]
        // [END paths['/{api_version}/interactions'].post:document]
        Assert.AreEqual(InteractionStatus.Completed, response.Interaction?.Status);
        Assert.IsFalse(string.IsNullOrEmpty(response.Interaction?.OutputText));
    }

    [TestMethod]
    public async Task TestApiVersionInteractionsPostDocumentPageRange()
    {
        // [START paths['/{api_version}/interactions'].post:document_page_range]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });
        var path = "report.pdf";

        // [setup]
        var tempDir = Path.Combine(Path.GetTempPath(), $"samples-{Guid.NewGuid():N}");
        Directory.CreateDirectory(tempDir);
        path = Path.Combine(tempDir, path);
        using (var httpClient = new HttpClient())
        {
            var bytes = await httpClient.GetByteArrayAsync("https://www.berkshirehathaway.com/letters/2023ltr.pdf");
            await File.WriteAllBytesAsync(path, bytes);
        }
        // [/setup]

        var data = Convert.ToBase64String(await File.ReadAllBytesAsync(path));
        List<Content> contents =
        [
            new TextContent { Text = "Summarize these pages." },
            new DocumentContent
            {
                Data = data,
                MimeType = DocumentContentMimeType.ApplicationPdf,
                // Only send pages 2 through 3 (1-indexed, inclusive).
                Processing = new DocumentStaticMediaProcessing
                {
                    PageOptions = new PageProcessingOptions
                    {
                        StartPage = 2,
                        EndPage = 3,
                    },
                },
            },
        ];

        var response = await client.Interactions.CreateAsync(new CreateModelInteraction
        {
            Model = "gemini-4-hydrogen",
            Input = contents,
        });
        Console.WriteLine(response.Interaction?.OutputText);

        // [cleanup]
        Directory.Delete(tempDir, recursive: true);
        // [/cleanup]
        // [END paths['/{api_version}/interactions'].post:document_page_range]
        Assert.AreEqual(InteractionStatus.Completed, response.Interaction?.Status);
        Assert.IsFalse(string.IsNullOrEmpty(response.Interaction?.OutputText));
    }

    [TestMethod]
    public async Task TestApiVersionInteractionsPostDocumentTextOnly()
    {
        // [START paths['/{api_version}/interactions'].post:document_text_only]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });
        var path = "report.pdf";

        // [setup]
        var tempDir = Path.Combine(Path.GetTempPath(), $"samples-{Guid.NewGuid():N}");
        Directory.CreateDirectory(tempDir);
        path = Path.Combine(tempDir, path);
        using (var httpClient = new HttpClient())
        {
            var bytes = await httpClient.GetByteArrayAsync("https://www.berkshirehathaway.com/letters/2023ltr.pdf");
            await File.WriteAllBytesAsync(path, bytes);
        }
        // [/setup]

        var data = Convert.ToBase64String(await File.ReadAllBytesAsync(path));
        List<Content> contents =
        [
            new TextContent { Text = "List the section headings." },
            new DocumentContent
            {
                Data = data,
                MimeType = DocumentContentMimeType.ApplicationPdf,
                // Send the extracted page text, without page images.
                Processing = new DocumentStaticMediaProcessing
                {
                    PageOptions = new PageProcessingOptions
                    {
                        ContentLayers = [PageProcessingOptionsContentLayer.PageText],
                    },
                },
            },
        ];

        var response = await client.Interactions.CreateAsync(new CreateModelInteraction
        {
            Model = "gemini-4-hydrogen",
            Input = contents,
        });
        Console.WriteLine(response.Interaction?.OutputText);

        // [cleanup]
        Directory.Delete(tempDir, recursive: true);
        // [/cleanup]
        // [END paths['/{api_version}/interactions'].post:document_text_only]
        Assert.AreEqual(InteractionStatus.Completed, response.Interaction?.Status);
        Assert.IsFalse(string.IsNullOrEmpty(response.Interaction?.OutputText));
    }

    [TestMethod]
    public async Task TestApiVersionInteractionsPostDocumentResolution()
    {
        // [START paths['/{api_version}/interactions'].post:document_resolution]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });
        var path = "report.pdf";

        // [setup]
        var tempDir = Path.Combine(Path.GetTempPath(), $"samples-{Guid.NewGuid():N}");
        Directory.CreateDirectory(tempDir);
        path = Path.Combine(tempDir, path);
        using (var httpClient = new HttpClient())
        {
            var bytes = await httpClient.GetByteArrayAsync("https://www.berkshirehathaway.com/letters/2023ltr.pdf");
            await File.WriteAllBytesAsync(path, bytes);
        }
        // [/setup]

        var data = Convert.ToBase64String(await File.ReadAllBytesAsync(path));
        List<Content> contents =
        [
            new TextContent { Text = "Which pages contain tables?" },
            new DocumentContent
            {
                Data = data,
                MimeType = DocumentContentMimeType.ApplicationPdf,
                // Skim the page images at low resolution.
                Resolution = MediaResolution.Low,
                Processing = new DocumentStaticMediaProcessing
                {
                    PageOptions = new PageProcessingOptions
                    {
                        ContentLayers = [PageProcessingOptionsContentLayer.PageImage],
                    },
                },
            },
        ];

        var response = await client.Interactions.CreateAsync(new CreateModelInteraction
        {
            Model = "gemini-4-hydrogen",
            Input = contents,
        });
        Console.WriteLine(response.Interaction?.OutputText);

        // [cleanup]
        Directory.Delete(tempDir, recursive: true);
        // [/cleanup]
        // [END paths['/{api_version}/interactions'].post:document_resolution]
        Assert.AreEqual(InteractionStatus.Completed, response.Interaction?.Status);
        Assert.IsFalse(string.IsNullOrEmpty(response.Interaction?.OutputText));
    }

    [TestMethod]
    public async Task TestApiVersionInteractionsPostDocumentOffice()
    {
        // [START paths['/{api_version}/interactions'].post:document_office]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });
        var path = "demo.docx";

        // [setup]
        var tempDir = Path.Combine(Path.GetTempPath(), $"samples-{Guid.NewGuid():N}");
        Directory.CreateDirectory(tempDir);
        path = Path.Combine(tempDir, path);
        using (var httpClient = new HttpClient())
        {
            var bytes = await httpClient.GetByteArrayAsync("https://calibre-ebook.com/downloads/demos/demo.docx");
            await File.WriteAllBytesAsync(path, bytes);
        }
        // [/setup]

        var data = Convert.ToBase64String(await File.ReadAllBytesAsync(path));
        List<Content> contents =
        [
            new TextContent { Text = "Summarize the first page." },
            new DocumentContent
            {
                Data = data,
                MimeType = DocumentContentMimeType.ApplicationVndOpenxmlformatsOfficedocumentWordprocessingmlDocument,
                Processing = new DocumentStaticMediaProcessing
                {
                    PageOptions = new PageProcessingOptions
                    {
                        StartPage = 1,
                        EndPage = 1,
                    },
                },
            },
        ];

        var response = await client.Interactions.CreateAsync(new CreateModelInteraction
        {
            Model = "gemini-4-hydrogen",
            Input = contents,
        });
        Console.WriteLine(response.Interaction?.OutputText);

        // [cleanup]
        Directory.Delete(tempDir, recursive: true);
        // [/cleanup]
        // [END paths['/{api_version}/interactions'].post:document_office]
        Assert.AreEqual(InteractionStatus.Completed, response.Interaction?.Status);
        Assert.IsFalse(string.IsNullOrEmpty(response.Interaction?.OutputText));
    }

    [TestMethod]
    public async Task TestApiVersionInteractionsPostDocumentSpreadsheet()
    {
        // [START paths['/{api_version}/interactions'].post:document_spreadsheet]
        var client = new Client(httpOptions: new HttpOptions { ApiVersion = "v1beta" });
        var path = "financials.xlsx";

        // [setup]
        var tempDir = Path.Combine(Path.GetTempPath(), $"samples-{Guid.NewGuid():N}");
        Directory.CreateDirectory(tempDir);
        path = Path.Combine(tempDir, path);
        using (var httpClient = new HttpClient())
        {
            var bytes = await httpClient.GetByteArrayAsync("https://go.microsoft.com/fwlink/?LinkID=521962");
            await File.WriteAllBytesAsync(path, bytes);
        }
        // [/setup]

        var data = Convert.ToBase64String(await File.ReadAllBytesAsync(path));
        List<Content> contents =
        [
            new TextContent { Text = "Which country has the highest sales?" },
            new DocumentContent
            {
                Data = data,
                MimeType = DocumentContentMimeType.ApplicationVndOpenxmlformatsOfficedocumentSpreadsheetmlSheet,
                Processing = new DocumentStaticMediaProcessing
                {
                    SpreadsheetOptions = new SpreadsheetProcessingOptions
                    {
                        SheetIndex = 1,
                        VisibleCells = "A1:P50",
                        ContentLayers =
                        [
                            SpreadsheetProcessingOptionsContentLayer.Data,
                            SpreadsheetProcessingOptionsContentLayer.Formulas,
                        ],
                    },
                },
            },
        ];

        var response = await client.Interactions.CreateAsync(new CreateModelInteraction
        {
            Model = "gemini-4-hydrogen",
            Input = contents,
        });
        Console.WriteLine(response.Interaction?.OutputText);

        // [cleanup]
        Directory.Delete(tempDir, recursive: true);
        // [/cleanup]
        // [END paths['/{api_version}/interactions'].post:document_spreadsheet]
        Assert.AreEqual(InteractionStatus.Completed, response.Interaction?.Status);
        Assert.IsFalse(string.IsNullOrEmpty(response.Interaction?.OutputText));
    }
}
