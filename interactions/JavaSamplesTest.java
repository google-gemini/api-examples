/**
 * Copyright 2026 Google LLC
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package com.google.genai.examples;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertNotNull;
import static org.junit.Assert.assertTrue;

import com.google.genai.Client;
import com.google.genai.gaos.models.agents.Agent;
import com.google.genai.gaos.models.agents.AgentListResponse;
import com.google.genai.gaos.models.agents.BaseEnvironment;
import com.google.genai.gaos.models.decisions.Answer;
import com.google.genai.gaos.models.decisions.ChoiceAnswer;
import com.google.genai.gaos.models.decisions.ChoiceQuestion;
import com.google.genai.gaos.models.decisions.ChoiceQuestionInstructions;
import com.google.genai.gaos.models.decisions.CreateDecisionRequest;
import com.google.genai.gaos.models.decisions.Input;
import com.google.genai.gaos.models.decisions.NoulAnswer;
import com.google.genai.gaos.models.decisions.NoulCriteria;
import com.google.genai.gaos.models.decisions.NoulQuestion;
import com.google.genai.gaos.models.decisions.NoulQuestionInstructions;
import com.google.genai.gaos.models.decisions.ScoreAnswer;
import com.google.genai.gaos.models.decisions.ScoreQuestion;
import com.google.genai.gaos.models.decisions.ScoreQuestionInstructions;
import com.google.genai.gaos.models.environments.CreateEnvironmentRequest;
import com.google.genai.gaos.models.environments.EnvironmentFile;
import com.google.genai.gaos.models.environments.GetEnvironmentFilesResponse;
import com.google.genai.gaos.models.interactions.AgentOption;
import com.google.genai.gaos.models.interactions.Annotation;
import com.google.genai.gaos.models.interactions.AntigravityAgentConfig;
import com.google.genai.gaos.models.interactions.AudioContent;
import com.google.genai.gaos.models.interactions.AudioResponseFormat;
import com.google.genai.gaos.models.interactions.CodeExecution;
import com.google.genai.gaos.models.interactions.ComputerUse;
import com.google.genai.gaos.models.interactions.Content;
import com.google.genai.gaos.models.interactions.CreateAgentInteraction;
import com.google.genai.gaos.models.interactions.CreateAgentInteractionEnvironment;
import com.google.genai.gaos.models.interactions.CreateModelInteraction;
import com.google.genai.gaos.models.interactions.CreateModelInteractionResponseFormat;
import com.google.genai.gaos.models.interactions.DocumentContent;
import com.google.genai.gaos.models.interactions.DocumentContentMimeType;
import com.google.genai.gaos.models.interactions.DocumentMediaProcessing;
import com.google.genai.gaos.models.interactions.DocumentProcessing;
import com.google.genai.gaos.models.interactions.DocumentStaticMediaProcessing;
import com.google.genai.gaos.models.interactions.FileSearch;
import com.google.genai.gaos.models.interactions.Function;
import com.google.genai.gaos.models.interactions.GenerationConfig;
import com.google.genai.gaos.models.interactions.GoogleMaps;
import com.google.genai.gaos.models.interactions.GoogleSearch;
import com.google.genai.gaos.models.interactions.ImageContent;
import com.google.genai.gaos.models.interactions.ImageContentMimeType;
import com.google.genai.gaos.models.interactions.Interaction;
import com.google.genai.gaos.models.interactions.InteractionStatus;
import com.google.genai.gaos.models.interactions.InteractionsInput;
import com.google.genai.gaos.models.interactions.MCPServer;
import com.google.genai.gaos.models.interactions.MediaResolution;
import com.google.genai.gaos.models.interactions.ModelOutputStep;
import com.google.genai.gaos.models.interactions.PageProcessingOptions;
import com.google.genai.gaos.models.interactions.PageProcessingOptionsContentLayer;
import com.google.genai.gaos.models.interactions.ResponseFormat;
import com.google.genai.gaos.models.interactions.Source;
import com.google.genai.gaos.models.interactions.SourceType;
import com.google.genai.gaos.models.interactions.SpeechAnnotation;
import com.google.genai.gaos.models.interactions.SpeechConfig;
import com.google.genai.gaos.models.interactions.SpeechConfigUnion;
import com.google.genai.gaos.models.interactions.SpreadsheetProcessingOptions;
import com.google.genai.gaos.models.interactions.SpreadsheetProcessingOptionsContentLayer;
import com.google.genai.gaos.models.interactions.Step;
import com.google.genai.gaos.models.interactions.TextContent;
import com.google.genai.gaos.models.interactions.ThinkingLevel;
import com.google.genai.gaos.models.interactions.ThinkingSummaries;
import com.google.genai.gaos.models.interactions.ThoughtStep;
import com.google.genai.gaos.models.interactions.ThoughtSummaryContent;
import com.google.genai.gaos.models.interactions.Tool;
import com.google.genai.gaos.models.interactions.ToolSearch;
import com.google.genai.gaos.models.interactions.URLContext;
import com.google.genai.gaos.models.interactions.UserInputStep;
import com.google.genai.gaos.models.interactions.VideoContent;
import com.google.genai.gaos.models.operations.CancelInteractionByIdResponse;
import com.google.genai.gaos.models.operations.CreateAgentResponse;
import com.google.genai.gaos.models.operations.CreateDecisionResponse;
import com.google.genai.gaos.models.operations.CreateInteractionRequestBody;
import com.google.genai.gaos.models.operations.CreateInteractionResponse;
import com.google.genai.gaos.models.operations.CreateTriggerResponse;
import com.google.genai.gaos.models.operations.GetAgentResponse;
import com.google.genai.gaos.models.operations.GetEnvironmentFilesRequest;
import com.google.genai.gaos.models.operations.GetInteractionByIdRequest;
import com.google.genai.gaos.models.operations.GetInteractionByIdResponse;
import com.google.genai.gaos.models.operations.ListAgentsResponse;
import com.google.genai.gaos.models.operations.ListEnvironmentsResponse;
import com.google.genai.gaos.models.triggers.Trigger;
import com.google.genai.gaos.models.triggers.TriggerCreateParams;
import com.google.genai.types.CreateFileSearchStoreConfig;
import com.google.genai.types.FileSearchStore;
import com.google.genai.types.HttpOptions;
import java.io.InputStream;
import java.net.URI;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Base64;
import java.util.Collections;
import java.util.List;
import java.util.Map;
import java.util.UUID;
import org.junit.Test;
import org.junit.runner.RunWith;
import org.junit.runners.JUnit4;

@RunWith(JUnit4.class)
@SuppressWarnings("JdkImmutableCollections")
public class JavaSamplesTest {

  @Test
  public void testApiVersionAgentsGetList() throws Exception {
    // [START paths['/{api_version}/agents'].get:list]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();
    ListAgentsResponse response = client.agents.list().call();
    List<Agent> agents =
        response.agentListResponse().flatMap(AgentListResponse::agents).orElse(List.of());
    for (Agent agent : agents) {
      agent.id().ifPresent(System.out::println);
    }
    // [END paths['/{api_version}/agents'].get:list]
  }

  @Test
  public void testApiVersionAgentsPostCreate() throws Exception {
    // [START paths['/{api_version}/agents'].post:create]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();
    String agentId = "research-assistant-" + UUID.randomUUID().toString().substring(0, 8);
    Agent agent =
        Agent.builder()
            .id(agentId)
            .baseAgent("antigravity-preview-09-2026")
            .description("A helpful research assistant.")
            .systemInstruction("You are a helpful research assistant.")
            .baseEnvironment(BaseEnvironment.of("remote"))
            .tools(List.of(new GoogleSearch()))
            .build();
    CreateAgentResponse response = client.agents.create(agent);
    System.out.println(response.agent().flatMap(Agent::id).orElse(""));

    // [cleanup]
    client.agents.delete(agentId);
    // [/cleanup]
    // [END paths['/{api_version}/agents'].post:create]
  }

  @Test
  public void testApiVersionAgentsPostWithSources() throws Exception {
    // [START paths['/{api_version}/agents'].post:with_sources]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();
    String agentId = "data-analyst-" + UUID.randomUUID().toString().substring(0, 8);
    com.google.genai.gaos.models.interactions.Environment env =
        com.google.genai.gaos.models.interactions.Environment.builder()
            .sources(
                List.of(
                    Source.builder()
                        .type(SourceType.INLINE)
                        .target(".agents/AGENTS.md")
                        .content(
                            "Always use matplotlib for charts. Include a summary table in every"
                                + " report.")
                        .build(),
                    Source.builder()
                        .type(SourceType.REPOSITORY)
                        .source("https://github.com/my-org/analysis-templates")
                        .target("/workspace/templates")
                        .build()))
            .build();
    Agent agent =
        Agent.builder()
            .id(agentId)
            .baseAgent("antigravity-preview-09-2026")
            .systemInstruction(
                "You are a data analyst. Always include visualizations and export results as PDF.")
            .baseEnvironment(BaseEnvironment.of(env))
            .build();
    CreateAgentResponse response = client.agents.create(agent);
    System.out.println("Created agent: " + response.agent().flatMap(Agent::id).orElse(""));

    // [cleanup]
    client.agents.delete(agentId);
    // [/cleanup]
    // [END paths['/{api_version}/agents'].post:with_sources]
  }

  @Test
  public void testApiVersionAgentsPostForkFromEnv() throws Exception {
    // [START paths['/{api_version}/agents'].post:fork_from_env]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();

    // Step 1: Set up the environment interactively.
    CreateAgentInteraction params =
        CreateAgentInteraction.builder()
            .agent(AgentOption.of("antigravity-preview-09-2026"))
            .input(
                InteractionsInput.of(
                    "Write a basic Hello World template to /workspace/template.py."))
            .environment(CreateAgentInteractionEnvironment.of("remote"))
            .build();
    CreateInteractionResponse interactionResponse =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        interactionResponse
            .interaction()
            .orElseThrow(() -> new RuntimeException("No interaction returned"));

    // Step 2: Fork that environment into a named agent.
    String agentId = "my-data-analyst-" + UUID.randomUUID().toString().substring(0, 8);
    Agent agent =
        Agent.builder()
            .id(agentId)
            .baseAgent("antigravity-preview-09-2026")
            .systemInstruction(
                "You are a data analyst. Use the template at /workspace/template.py for all"
                    + " reports.")
            .baseEnvironment(BaseEnvironment.of(interaction.environmentId().orElse("")))
            .build();
    CreateAgentResponse agentResponse = client.agents.create(agent);
    System.out.println("Forked agent: " + agentResponse.agent().flatMap(Agent::id).orElse(""));

    // [cleanup]
    client.agents.delete(agentId);
    // [/cleanup]
    // [END paths['/{api_version}/agents'].post:fork_from_env]
  }

  @Test
  public void testApiVersionAgentsIdDeleteDelete() throws Exception {
    // [START paths['/{api_version}/agents/{id}'].delete:delete]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();

    // [setup]
    String agentId = "delete-test-" + UUID.randomUUID().toString().substring(0, 8);
    client.agents.create(
        Agent.builder()
            .id(agentId)
            .baseAgent("antigravity-preview-09-2026")
            .description("Temporary agent for deletion.")
            .baseEnvironment(BaseEnvironment.of("remote"))
            .build());
    // [/setup]

    client.agents.delete(agentId);
    System.out.println("Agent deleted successfully.");
    // [END paths['/{api_version}/agents/{id}'].delete:delete]
  }

  @Test
  public void testApiVersionAgentsIdGetGet() throws Exception {
    // [START paths['/{api_version}/agents/{id}'].get:get]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();

    // [setup]
    String agentId = "test-agent-" + UUID.randomUUID().toString().substring(0, 8);
    client.agents.create(
        Agent.builder()
            .id(agentId)
            .baseAgent("antigravity-preview-09-2026")
            .description("A test agent.")
            .baseEnvironment(BaseEnvironment.of("remote"))
            .build());
    // [/setup]

    GetAgentResponse response = client.agents.get(agentId);
    Agent agent = response.agent().orElseThrow(() -> new RuntimeException("No agent returned"));
    System.out.println(agent.id().orElse(""));

    // [cleanup]
    client.agents.delete(agentId);
    // [/cleanup]
    // [END paths['/{api_version}/agents/{id}'].get:get]
  }

  @Test
  public void testApiVersionEnvironmentsGetList() throws Exception {
    // [START paths['/{api_version}/environments'].get:list]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();
    ListEnvironmentsResponse response = client.environments.listEnvironmentsDirect();
    for (com.google.genai.gaos.models.environments.Environment env :
        response.listEnvironmentsResponse().flatMap(res -> res.environments()).orElse(List.of())) {
      System.out.println(env.id().orElse(""));
    }
    // [END paths['/{api_version}/environments'].get:list]
  }

  @Test
  public void testApiVersionEnvironmentsPostCreate() throws Exception {
    // [START paths['/{api_version}/environments'].post:create]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();
    CreateEnvironmentRequest request =
        CreateEnvironmentRequest.builder()
            .sources(
                List.of(
                    Source.builder()
                        .type(SourceType.INLINE)
                        .target("main.py")
                        .content("print('Hello, World!')")
                        .build()))
            .build();
    com.google.genai.gaos.models.environments.Environment environment =
        client.environments.createEnvironment(request).environment().orElseThrow();
    System.out.println(environment.id().orElse(""));

    // [cleanup]
    environment.id().ifPresent(id -> client.environments.deleteEnvironment(id));
    // [/cleanup]
    // [END paths['/{api_version}/environments'].post:create]
  }

  @Test
  public void testApiVersionEnvironmentsPostCopy() throws Exception {
    // [START paths['/{api_version}/environments'].post:copy]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();

    // [setup]
    CreateEnvironmentRequest setupReq =
        CreateEnvironmentRequest.builder()
            .sources(
                List.of(
                    Source.builder()
                        .type(SourceType.INLINE)
                        .target("main.py")
                        .content("print('Hello')")
                        .build()))
            .build();
    com.google.genai.gaos.models.environments.Environment sourceEnv =
        client.environments.createEnvironment(setupReq).environment().orElseThrow();
    String sourceEnvId = sourceEnv.id().orElseThrow();
    // [/setup]

    CreateEnvironmentRequest request =
        CreateEnvironmentRequest.builder().fromEnvironment(sourceEnvId).build();
    com.google.genai.gaos.models.environments.Environment environment =
        client.environments.createEnvironment(request).environment().orElseThrow();
    System.out.println(environment.id().orElse(""));

    // [cleanup]
    environment.id().ifPresent(id -> client.environments.deleteEnvironment(id));
    client.environments.deleteEnvironment(sourceEnvId);
    // [/cleanup]
    // [END paths['/{api_version}/environments'].post:copy]
  }

  @Test
  public void testApiVersionEnvironmentsEnvironmentFilesPathGetListFiles() throws Exception {
    // [START paths['/{api_version}/environments/{environment}/files/{path}'].get:list_files]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();

    // [setup]
    CreateEnvironmentRequest createReq =
        CreateEnvironmentRequest.builder()
            .sources(
                List.of(
                    Source.builder()
                        .type(SourceType.INLINE)
                        .target("src/main.py")
                        .content("print('Hello')")
                        .build()))
            .build();
    com.google.genai.gaos.models.environments.Environment created =
        client.environments.createEnvironment(createReq).environment().orElseThrow();
    String envId = created.id().orElseThrow();
    // [/setup]

    com.google.genai.gaos.models.operations.GetEnvironmentFilesResponse response =
        client
            .environments
            .files()
            .list(GetEnvironmentFilesRequest.builder().environment(envId).path("src").build());
    GetEnvironmentFilesResponse filesResponse =
        response.getEnvironmentFilesResponse().orElseThrow();
    for (EnvironmentFile file : filesResponse.files().orElse(List.of())) {
      System.out.println(
          file.name().orElse("")
              + " "
              + file.type().map(Object::toString).orElse("")
              + " "
              + file.sizeBytes().orElse(""));
    }

    // [cleanup]
    client.environments.deleteEnvironment(envId);
    // [/cleanup]
    // [END paths['/{api_version}/environments/{environment}/files/{path}'].get:list_files]
  }

  @Test
  public void testApiVersionEnvironmentsEnvironmentFilesPathGetGetFile() throws Exception {
    // [START paths['/{api_version}/environments/{environment}/files/{path}'].get:get_file]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();

    // [setup]
    CreateEnvironmentRequest createReq =
        CreateEnvironmentRequest.builder()
            .sources(
                List.of(
                    Source.builder()
                        .type(SourceType.INLINE)
                        .target("main.py")
                        .content("print('Hello')")
                        .build()))
            .build();
    com.google.genai.gaos.models.environments.Environment created =
        client.environments.createEnvironment(createReq).environment().orElseThrow();
    String envId = created.id().orElseThrow();
    // [/setup]

    com.google.genai.gaos.models.operations.GetEnvironmentFilesResponse response =
        client
            .environments
            .files()
            .list(GetEnvironmentFilesRequest.builder().environment(envId).path("main.py").build());
    GetEnvironmentFilesResponse filesResponse =
        response.getEnvironmentFilesResponse().orElseThrow();
    for (EnvironmentFile file : filesResponse.files().orElse(List.of())) {
      System.out.println(file.name().orElse("") + " " + file.sizeBytes().orElse(""));
    }

    // [cleanup]
    client.environments.deleteEnvironment(envId);
    // [/cleanup]
    // [END paths['/{api_version}/environments/{environment}/files/{path}'].get:get_file]
  }

  @Test
  public void testApiVersionEnvironmentsIdDeleteDelete() throws Exception {
    // [START paths['/{api_version}/environments/{id}'].delete:delete]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();

    // [setup]
    CreateEnvironmentRequest request =
        CreateEnvironmentRequest.builder()
            .sources(
                List.of(
                    Source.builder()
                        .type(SourceType.INLINE)
                        .target("main.py")
                        .content("print('Hello')")
                        .build()))
            .build();
    com.google.genai.gaos.models.environments.Environment created =
        client.environments.createEnvironment(request).environment().orElseThrow();
    String envId = created.id().orElseThrow();
    // [/setup]

    client.environments.deleteEnvironment(envId);
    System.out.println(
        "com.google.genai.gaos.models.environments.Environment deleted successfully.");
    // [END paths['/{api_version}/environments/{id}'].delete:delete]
  }

  @Test
  public void testApiVersionEnvironmentsIdGetGet() throws Exception {
    // [START paths['/{api_version}/environments/{id}'].get:get]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();

    // [setup]
    CreateEnvironmentRequest request =
        CreateEnvironmentRequest.builder()
            .sources(
                List.of(
                    Source.builder()
                        .type(SourceType.INLINE)
                        .target("main.py")
                        .content("print('Hello')")
                        .build()))
            .build();
    com.google.genai.gaos.models.environments.Environment created =
        client.environments.createEnvironment(request).environment().orElseThrow();
    String envId = created.id().orElseThrow();
    // [/setup]

    com.google.genai.gaos.models.environments.Environment environment =
        client.environments.getEnvironment(envId).environment().orElseThrow();
    System.out.println(environment.id().orElse(""));

    // [cleanup]
    client.environments.deleteEnvironment(envId);
    // [/cleanup]
    // [END paths['/{api_version}/environments/{id}'].get:get]
  }

  @Test
  public void testApiVersionInteractionsPostSimple() throws Exception {
    // [START paths['/{api_version}/interactions'].post:simple]

    Client client = new Client();
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .input(InteractionsInput.of("Hello, how are you?"))
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.outputText().orElse(""));
    // [END paths['/{api_version}/interactions'].post:simple]
  }

  @Test
  public void testApiVersionInteractionsPostMultiTurn() throws Exception {
    // [START paths['/{api_version}/interactions'].post:multi_turn]

    Client client = new Client();
    List<Step> conversation =
        List.of(
            UserInputStep.builder()
                .content(List.of(TextContent.builder().text("Hello!").build()))
                .build(),
            ModelOutputStep.builder()
                .content(
                    List.of(
                        TextContent.builder().text("Hi there! How can I help you today?").build()))
                .build(),
            UserInputStep.builder()
                .content(
                    List.of(TextContent.builder().text("What is the capital of France?").build()))
                .build());
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .input(InteractionsInput.ofStep(conversation))
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.outputText().orElse(""));
    // [END paths['/{api_version}/interactions'].post:multi_turn]
  }

  @Test
  public void testApiVersionInteractionsPostMultimodalImage() throws Exception {
    // [START paths['/{api_version}/interactions'].post:multimodal_image]

    Client client = new Client();
    List<Content> content =
        List.of(
            TextContent.builder().text("What is in this picture?").build(),
            ImageContent.builder()
                .data("BASE64_ENCODED_IMAGE")
                .mimeType(ImageContentMimeType.IMAGE_PNG)
                .build());
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .input(InteractionsInput.ofContent(content))
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.outputText().orElse(""));
    // [END paths['/{api_version}/interactions'].post:multimodal_image]
  }

  @Test
  public void testApiVersionInteractionsPostFunctionCalling() throws Exception {
    // [START paths['/{api_version}/interactions'].post:function_calling]

    Client client = new Client();
    Map<String, Object> parameters =
        Map.of(
            "type", "object",
            "properties",
                Map.of(
                    "location",
                    Map.of(
                        "type", "string",
                        "description", "The city and state, e.g. San Francisco, CA")),
            "required", List.of("location"));
    Function functionTool =
        Function.builder()
            .name("get_weather")
            .description("Get the current weather in a given location")
            .parameters(parameters)
            .build();
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .tools(List.of(functionTool))
            .input(InteractionsInput.of("What is the weather like in Boston, MA?"))
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    List<Step> steps = interaction.steps().orElse(List.of());
    if (!steps.isEmpty()) {
      System.out.println(steps.get(steps.size() - 1));
    }
    // [END paths['/{api_version}/interactions'].post:function_calling]
  }

  @Test
  public void testApiVersionInteractionsPostDeepResearch() throws Exception {
    // [START paths['/{api_version}/interactions'].post:deep_research]

    Client client = new Client();
    CreateAgentInteraction params =
        CreateAgentInteraction.builder()
            .agent(AgentOption.of("deep-research-preview-04-2026"))
            .input(InteractionsInput.of("find a cure to cancer"))
            .background(true)
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.status().map(InteractionStatus::value).orElse(""));
    // [END paths['/{api_version}/interactions'].post:deep_research]
  }

  @Test
  public void testApiVersionInteractionsPostAntigravity() throws Exception {
    // [START paths['/{api_version}/interactions'].post:antigravity]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();
    CreateAgentInteraction params =
        CreateAgentInteraction.builder()
            .agent(AgentOption.of("antigravity-preview-09-2026"))
            .input(
                InteractionsInput.of(
                    "Read Hacker News, summarize the top 5 stories, and save results as a markdown"
                        + " file."))
            .environment(CreateAgentInteractionEnvironment.of("remote"))
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.outputText().orElse(""));
    // [END paths['/{api_version}/interactions'].post:antigravity]
  }

  @Test
  public void testApiVersionInteractionsPostReuseEnv() throws Exception {
    // [START paths['/{api_version}/interactions'].post:reuse_env]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();

    // Step 1: Create an interaction with a fresh remote environment.
    CreateAgentInteraction params1 =
        CreateAgentInteraction.builder()
            .agent(AgentOption.of("antigravity-preview-09-2026"))
            .input(InteractionsInput.of("Write a hello world script at /workspace/hello.py."))
            .environment(CreateAgentInteractionEnvironment.of("remote"))
            .build();
    CreateInteractionResponse response1 =
        client.interactions.create(CreateInteractionRequestBody.of(params1));
    Interaction interaction1 =
        response1.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println("Environment ID: " + interaction1.environmentId().orElse(""));

    // Step 2: Reuse the same environment in a follow-up interaction.
    CreateAgentInteraction params2 =
        CreateAgentInteraction.builder()
            .agent(AgentOption.of("antigravity-preview-09-2026"))
            .input(
                InteractionsInput.of(
                    "Modify the script to accept a name argument and greet the user."))
            .environment(
                CreateAgentInteractionEnvironment.of(interaction1.environmentId().orElse("")))
            .previousInteractionId(interaction1.id().orElse(null))
            .build();
    CreateInteractionResponse response2 =
        client.interactions.create(CreateInteractionRequestBody.of(params2));
    Interaction interaction2 =
        response2.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction2.outputText().orElse(""));
    // [END paths['/{api_version}/interactions'].post:reuse_env]
  }

  @Test
  public void testApiVersionInteractionsPostWithSources() throws Exception {
    // [START paths['/{api_version}/interactions'].post:with_sources]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();
    com.google.genai.gaos.models.interactions.Environment env =
        com.google.genai.gaos.models.interactions.Environment.builder()
            .sources(
                List.of(
                    Source.builder()
                        .type(SourceType.REPOSITORY)
                        .source("https://github.com/octocat/Spoon-Knife")
                        .target("/workspace/repo")
                        .build(),
                    Source.builder()
                        .type(SourceType.INLINE)
                        .content("Focus on Python files only.")
                        .target("/workspace/notes.txt")
                        .build()))
            .build();
    CreateAgentInteraction params =
        CreateAgentInteraction.builder()
            .agent(AgentOption.of("antigravity-preview-09-2026"))
            .input(
                InteractionsInput.of(
                    "List all files under /workspace and summarize what you find."))
            .environment(CreateAgentInteractionEnvironment.of(env))
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.outputText().orElse(""));
    // [END paths['/{api_version}/interactions'].post:with_sources]
  }

  @Test
  public void testApiVersionInteractionsPostCustomAgent() throws Exception {
    // [START paths['/{api_version}/interactions'].post:custom_agent]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();

    // Step 1: Create a custom agent.
    String agentId = "code-reviewer-" + UUID.randomUUID().toString().substring(0, 8);
    com.google.genai.gaos.models.interactions.Environment baseEnv =
        com.google.genai.gaos.models.interactions.Environment.builder()
            .sources(
                List.of(
                    Source.builder()
                        .type(SourceType.REPOSITORY)
                        .source("https://github.com/octocat/Spoon-Knife")
                        .target("/workspace/repo")
                        .build()))
            .build();
    Agent customAgent =
        Agent.builder()
            .id(agentId)
            .baseAgent("antigravity-preview-09-2026")
            .systemInstruction(
                "You are a senior code reviewer. Check every file for bugs, style issues, and"
                    + " security vulnerabilities.")
            .baseEnvironment(BaseEnvironment.of(baseEnv))
            .build();
    client.agents.create(customAgent);

    // Step 2: Use the custom agent.
    CreateAgentInteraction params =
        CreateAgentInteraction.builder()
            .agent(AgentOption.of(agentId))
            .input(
                InteractionsInput.of(
                    "Review the latest changes in /workspace/repo/src and file a summary."))
            .environment(CreateAgentInteractionEnvironment.of("remote"))
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.outputText().orElse(""));

    // [cleanup]
    client.agents.delete(agentId);
    // [/cleanup]
    // [END paths['/{api_version}/interactions'].post:custom_agent]
  }

  @Test
  public void testApiVersionInteractionsIdDeleteDelete() throws Exception {
    // [START paths['/{api_version}/interactions/{id}'].delete:delete]

    Client client = new Client();

    // [setup]
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .input(InteractionsInput.of("Hello"))
            .build();
    CreateInteractionResponse created =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    String interactionId = created.interaction().flatMap(Interaction::id).orElseThrow();
    // [/setup]

    client.interactions.delete(interactionId);
    System.out.println("Interaction deleted successfully.");
    // [END paths['/{api_version}/interactions/{id}'].delete:delete]
  }

  @Test
  public void testApiVersionInteractionsIdGetGet() throws Exception {
    // [START paths['/{api_version}/interactions/{id}'].get:get]

    Client client = new Client();

    // [setup]
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .input(InteractionsInput.of("Say hello."))
            .build();
    CreateInteractionResponse created =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    String interactionId = created.interaction().flatMap(Interaction::id).orElseThrow();
    // [/setup]

    GetInteractionByIdResponse getResponse =
        client.interactions.get(new GetInteractionByIdRequest(interactionId));
    Interaction interaction =
        getResponse
            .interaction()
            .orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.status().map(InteractionStatus::value).orElse(""));
    // [END paths['/{api_version}/interactions/{id}'].get:get]
  }

  @Test
  public void testApiVersionInteractionsIdCancelPostCancel() throws Exception {
    // [START paths['/{api_version}/interactions/{id}/cancel'].post:cancel]

    Client client = new Client();

    // Start a background interaction so it stays in-progress.
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .input(InteractionsInput.of("Write a long essay about the history of computing."))
            .tools(List.of(new ComputerUse()))
            .background(true)
            .build();
    CreateInteractionResponse created =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    String interactionId = created.interaction().flatMap(Interaction::id).orElseThrow();

    // Cancel the in-progress interaction.
    CancelInteractionByIdResponse cancelResponse = client.interactions.cancel(interactionId);
    Interaction interaction =
        cancelResponse
            .interaction()
            .orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.status().map(InteractionStatus::value).orElse(""));
    // [END paths['/{api_version}/interactions/{id}/cancel'].post:cancel]
  }

  @Test
  public void testSchemaCodeexecutionCodeExecution() throws Exception {
    // [START components.schemas.CodeExecution:code_execution]

    Client client = new Client();
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .tools(List.of(new CodeExecution()))
            .input(InteractionsInput.of("Calculate the first 10 Fibonacci numbers"))
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.outputText().orElse(""));
    // [END components.schemas.CodeExecution:code_execution]
  }

  @Test
  public void testSchemaComputeruseComputerUse() throws Exception {
    // [START components.schemas.ComputerUse:computer_use]

    Client client = new Client();
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .tools(List.of(new ComputerUse()))
            .input(InteractionsInput.of("Find a flight to Tokyo"))
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.outputText().orElse(""));
    // [END components.schemas.ComputerUse:computer_use]
  }

  @Test
  public void testSchemaFilesearchFileSearch() throws Exception {
    // [START components.schemas.FileSearch:file_search]

    Client client = new Client();

    // Create a file search store so we have a valid one to use.
    FileSearchStore store =
        client.fileSearchStores.create(CreateFileSearchStoreConfig.builder().build());
    String storeName = store.name().orElseThrow();

    FileSearch tool = FileSearch.builder().fileSearchStoreNames(List.of(storeName)).build();
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .tools(List.of(tool))
            .input(InteractionsInput.of("What documents are available?"))
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.outputText().orElse(""));

    // [cleanup]
    client.fileSearchStores.delete(storeName, null);
    // [/cleanup]
    // [END components.schemas.FileSearch:file_search]
  }

  @Test
  public void testSchemaFunctionFunctionCalling() throws Exception {
    // [START components.schemas.Function:function_calling]

    Client client = new Client();
    Map<String, Object> parameters =
        Map.of(
            "type", "object",
            "properties",
                Map.of(
                    "location",
                    Map.of(
                        "type", "string",
                        "description", "The city and state, e.g. San Francisco, CA")),
            "required", List.of("location"));
    Function functionTool =
        Function.builder()
            .name("get_weather")
            .description("Get the current weather in a given location")
            .parameters(parameters)
            .build();
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .tools(List.of(functionTool))
            .input(InteractionsInput.of("What is the weather like in Boston?"))
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    List<Step> steps = interaction.steps().orElse(List.of());
    if (!steps.isEmpty()) {
      System.out.println(steps.get(steps.size() - 1));
    }
    // [END components.schemas.Function:function_calling]
  }

  @Test
  public void testSchemaGooglemapsGoogleMaps() throws Exception {
    // [START components.schemas.GoogleMaps:google_maps]

    Client client = new Client();
    GoogleMaps tool = GoogleMaps.builder().latitude(37.7749).longitude(-122.4194).build();
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .tools(List.of(tool))
            .input(InteractionsInput.of("What is the best food near me?"))
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.outputText().orElse(""));
    // [END components.schemas.GoogleMaps:google_maps]
  }

  @Test
  public void testSchemaGooglesearchGoogleSearch() throws Exception {
    // [START components.schemas.GoogleSearch:google_search]

    Client client = new Client();
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .tools(List.of(new GoogleSearch()))
            .input(InteractionsInput.of("Who is the current president of France?"))
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.outputText().orElse(""));
    // [END components.schemas.GoogleSearch:google_search]
  }

  @Test
  public void testSchemaMcpserverMcpServer() throws Exception {
    // [START components.schemas.McpServer:mcp_server]

    Client client = new Client();
    MCPServer mcpTool =
        MCPServer.builder()
            .name("weather_service")
            .url("https://gemini-api-demos.uc.r.appspot.com/mcp")
            .build();
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .tools(List.of(mcpTool))
            .input(
                InteractionsInput.of(
                    "Today is 12-05-2025, what is the temperature today in London?"))
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.outputText().orElse(""));
    // [END components.schemas.McpServer:mcp_server]
  }

  @Test
  public void testSchemaUrlcontextUrlContext() throws Exception {
    // [START components.schemas.UrlContext:url_context]

    Client client = new Client();
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .tools(List.of(new URLContext()))
            .input(InteractionsInput.of("Summarize https://www.example.com"))
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.outputText().orElse(""));
    // [END components.schemas.UrlContext:url_context]
  }

  @Test
  public void testApiVersionTriggersPostCreate() throws Exception {
    // [START paths['/{api_version}/triggers'].post:create]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();
    CreateAgentInteraction interaction =
        CreateAgentInteraction.builder()
            .agent(AgentOption.of("antigravity-preview-09-2026"))
            .input(InteractionsInput.of("Summarize top news stories."))
            .environment(CreateAgentInteractionEnvironment.of("remote"))
            .build();
    TriggerCreateParams params =
        TriggerCreateParams.builder()
            .schedule("0 9 * * *")
            .timeZone("America/New_York")
            .interaction(interaction)
            .build();
    CreateTriggerResponse response = client.triggers.create(params);
    Trigger trigger =
        response.trigger().orElseThrow(() -> new RuntimeException("No trigger returned"));
    System.out.println(
        trigger.id().orElse("")
            + " "
            + trigger.interaction().flatMap(CreateAgentInteraction::agent).orElse(null));

    // [cleanup]
    trigger.id().ifPresent(client.triggers::delete);
    // [/cleanup]
    // [END paths['/{api_version}/triggers'].post:create]
  }

  @Test
  public void testApiVersionDecisionsPostNoul() throws Exception {
    // [START paths['/{api_version}/decisions'].post:noul]

    Client client =
        Client.builder()
            .httpOptions(HttpOptions.builder().apiVersion("v1beta").build())
            .build();
    CreateDecisionRequest request =
        CreateDecisionRequest.builder()
            .model("gemini-decision-1")
            .input(
                Input.of(
                    "Customer message: Hi, I was charged twice for my monthly subscription this"
                        + " morning. Can you refund the duplicate charge?"))
            .questions(
                Map.of(
                    "needs_billing_refund",
                    NoulQuestion.builder()
                        .instructions(
                            NoulQuestionInstructions.of(
                                "Determine whether the customer is requesting a billing refund."))
                        .criteria(
                            NoulCriteria.builder()
                                .trueDescription(
                                    "The customer explicitly asks for a refund or reversal of a"
                                        + " charge.")
                                .falseDescription(
                                    "The customer is asking a general question or reporting a"
                                        + " non-billing issue.")
                                .build())
                        .build()))
            .build();
    CreateDecisionResponse response = client.decisions.create(request);
    Map<String, Answer> answers =
        response.createDecisionResponse().flatMap(r -> r.answers()).orElse(Map.of());
    Answer answer = answers.get("needs_billing_refund");
    if (answer instanceof NoulAnswer noulAnswer) {
      System.out.println(
          "P(true)="
              + noulAnswer.noul().orElse(0.0)
              + ", confidence="
              + noulAnswer.confidence().orElse(0.0));
    }
    // [END paths['/{api_version}/decisions'].post:noul]
    assertTrue(answer instanceof NoulAnswer);
    NoulAnswer noulAnswer = (NoulAnswer) answer;
    assertTrue(noulAnswer.noul().orElse(0.0) > 0.5);
    assertTrue(noulAnswer.confidence().orElse(0.0) > 0.5);
  }

  @Test
  public void testApiVersionDecisionsPostChoice() throws Exception {
    // [START paths['/{api_version}/decisions'].post:choice]

    Client client =
        Client.builder()
            .httpOptions(HttpOptions.builder().apiVersion("v1beta").build())
            .build();
    CreateDecisionRequest request =
        CreateDecisionRequest.builder()
            .model("gemini-decision-1")
            .input(
                Input.of(
                    "Customer message: Every time I click Export to PDF, the app freezes and"
                        + " crashes with error code 504."))
            .questions(
                Map.of(
                    "ticket_route",
                    ChoiceQuestion.builder()
                        .instructions(
                            ChoiceQuestionInstructions.of(
                                "Route the support ticket to the most appropriate team."))
                        .criteria(
                            Map.of(
                                "billing",
                                "Invoices, charges, refunds, or subscription plan changes.",
                                "technical_support",
                                "Bugs, crashes, errors, or product functionality issues.",
                                "account_access",
                                "Login, password reset, or two-factor authentication issues."))
                        .build()))
            .build();
    CreateDecisionResponse response = client.decisions.create(request);
    Map<String, Answer> answers =
        response.createDecisionResponse().flatMap(r -> r.answers()).orElse(Map.of());
    Answer answer = answers.get("ticket_route");
    if (answer instanceof ChoiceAnswer choiceAnswer) {
      System.out.println(
          "choice="
              + choiceAnswer.choice().orElse("")
              + ", confidence="
              + choiceAnswer.confidence().orElse(0.0)
              + ", probabilities="
              + choiceAnswer.probabilities().orElse(Map.of()));
    }
    // [END paths['/{api_version}/decisions'].post:choice]
    assertTrue(answer instanceof ChoiceAnswer);
    ChoiceAnswer choiceAnswer = (ChoiceAnswer) answer;
    assertEquals("technical_support", choiceAnswer.choice().orElse(""));
    assertTrue(
        choiceAnswer.probabilities().orElse(Map.of()).getOrDefault("technical_support", 0.0) > 0.5);
  }

  @Test
  public void testApiVersionDecisionsPostScore() throws Exception {
    // [START paths['/{api_version}/decisions'].post:score]

    Client client =
        Client.builder()
            .httpOptions(HttpOptions.builder().apiVersion("v1beta").build())
            .build();
    CreateDecisionRequest request =
        CreateDecisionRequest.builder()
            .model("gemini-decision-1")
            .input(
                Input.of(
                    "Draft reply: Duplicate charge refunded ($19.99) to your Visa ending in 4242."
                        + " It will appear on your statement within 3-5 business days."))
            .questions(
                Map.of(
                    "clarity",
                    ScoreQuestion.builder()
                        .instructions(
                            ScoreQuestionInstructions.of(
                                "Score the clarity and actionability of the customer support"
                                    + " reply."))
                        .criteria(
                            List.of(
                                "Unclear, confusing, or missing key details.",
                                "Partially clear, but leaves important questions unanswered.",
                                "Clear, concise, and gives concrete details and timeline."))
                        .build()))
            .build();
    CreateDecisionResponse response = client.decisions.create(request);
    Map<String, Answer> answers =
        response.createDecisionResponse().flatMap(r -> r.answers()).orElse(Map.of());
    Answer answer = answers.get("clarity");
    if (answer instanceof ScoreAnswer scoreAnswer) {
      System.out.println(
          "score="
              + scoreAnswer.score().orElse(0.0)
              + ", confidence="
              + scoreAnswer.confidence().orElse(0.0)
              + ", probabilities="
              + scoreAnswer.probabilities().orElse(Map.of()));
    }
    // [END paths['/{api_version}/decisions'].post:score]
    assertTrue(answer instanceof ScoreAnswer);
    ScoreAnswer scoreAnswer = (ScoreAnswer) answer;
    assertTrue(scoreAnswer.score().orElse(0.0) > 1.0);
    assertEquals(3, scoreAnswer.probabilities().orElse(Map.of()).size());
  }

  @Test
  public void testApiVersionDecisionsPostBatch() throws Exception {
    // [START paths['/{api_version}/decisions'].post:batch]

    Client client =
        Client.builder()
            .httpOptions(HttpOptions.builder().apiVersion("v1beta").build())
            .build();
    CreateDecisionRequest request =
        CreateDecisionRequest.builder()
            .model("gemini-decision-1")
            .input(
                Input.of(
                    "Customer message: Production API requests have been failing with 503 errors"
                        + " for the past 20 minutes, blocking all checkout traffic!"))
            .questions(
                Map.of(
                    "is_outage",
                    NoulQuestion.builder()
                        .instructions(
                            NoulQuestionInstructions.of(
                                "Determine whether the customer is reporting an active production"
                                    + " outage."))
                        .build(),
                    "priority",
                    ChoiceQuestion.builder()
                        .instructions(
                            ChoiceQuestionInstructions.of("Select the incident priority level."))
                        .criteria(
                            Map.of(
                                "p1_critical",
                                "Production outage blocking core business traffic.",
                                "p2_high",
                                "Major feature degraded with a workaround available.",
                                "p3_normal",
                                "Minor bug or general question."))
                        .build(),
                    "urgency",
                    ScoreQuestion.builder()
                        .instructions(
                            ScoreQuestionInstructions.of(
                                "Rate the urgency of immediate escalation."))
                        .criteria(
                            List.of(
                                "Routine inquiry, standard SLA.",
                                "Time-sensitive issue needing same-day follow-up.",
                                "Immediate escalation required for active production impact."))
                        .build()))
            .build();
    CreateDecisionResponse response = client.decisions.create(request);
    Map<String, Answer> answers =
        response.createDecisionResponse().flatMap(r -> r.answers()).orElse(Map.of());
    for (Map.Entry<String, Answer> entry : answers.entrySet()) {
      Answer answer = entry.getValue();
      if (answer instanceof NoulAnswer noulAnswer) {
        System.out.println(entry.getKey() + ": P(true)=" + noulAnswer.noul().orElse(0.0));
      } else if (answer instanceof ChoiceAnswer choiceAnswer) {
        System.out.println(entry.getKey() + ": choice=" + choiceAnswer.choice().orElse(""));
      } else if (answer instanceof ScoreAnswer scoreAnswer) {
        System.out.println(entry.getKey() + ": score=" + scoreAnswer.score().orElse(0.0));
      }
    }
    // [END paths['/{api_version}/decisions'].post:batch]
    assertNotNull(answers);
    assertEquals(3, answers.size());
    assertTrue(((NoulAnswer) answers.get("is_outage")).noul().orElse(0.0) > 0.5);
    assertEquals("p1_critical", ((ChoiceAnswer) answers.get("priority")).choice().orElse(""));
    assertTrue(((ScoreAnswer) answers.get("urgency")).score().orElse(0.0) > 1.0);
  }

  @Test
  public void testApiVersionInteractionsPostDocument() throws Exception {
    // [START paths['/{api_version}/interactions'].post:document]

    Client client = new Client();
    Path path = Path.of("report.pdf");

    // [setup]
    path = Files.createTempDirectory("samples").resolve(path);
    try (InputStream in =
        URI.create("https://www.berkshirehathaway.com/letters/2023ltr.pdf").toURL().openStream()) {
      Files.copy(in, path);
    }
    // [/setup]

    String data = Base64.getEncoder().encodeToString(Files.readAllBytes(path));
    List<Content> content =
        List.of(
            TextContent.builder().text("Summarize this document.").build(),
            DocumentContent.builder()
                .data(data)
                .mimeType(DocumentContentMimeType.APPLICATION_PDF)
                .build());
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .input(InteractionsInput.ofContent(content))
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.outputText().orElse(""));
    // [END paths['/{api_version}/interactions'].post:document]
    assertEquals(InteractionStatus.COMPLETED, interaction.status().orElse(null));
    assertFalse(interaction.outputText().orElse("").isEmpty());
  }

  @Test
  public void testApiVersionInteractionsPostDocumentPageRange() throws Exception {
    // [START paths['/{api_version}/interactions'].post:document_page_range]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();
    Path path = Path.of("report.pdf");

    // [setup]
    path = Files.createTempDirectory("samples").resolve(path);
    try (InputStream in =
        URI.create("https://www.berkshirehathaway.com/letters/2023ltr.pdf").toURL().openStream()) {
      Files.copy(in, path);
    }
    // [/setup]

    String data = Base64.getEncoder().encodeToString(Files.readAllBytes(path));
    List<Content> content =
        List.of(
            TextContent.builder().text("Summarize these pages.").build(),
            DocumentContent.builder()
                .data(data)
                .mimeType(DocumentContentMimeType.APPLICATION_PDF)
                // Only send pages 2 through 3 (1-indexed, inclusive).
                .processing(
                    DocumentProcessing.of(
                        DocumentMediaProcessing.of(
                            DocumentStaticMediaProcessing.builder()
                                .pageOptions(
                                    PageProcessingOptions.builder().startPage(2).endPage(3).build())
                                .build())))
                .build());
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .input(InteractionsInput.ofContent(content))
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.outputText().orElse(""));
    // [END paths['/{api_version}/interactions'].post:document_page_range]
    assertEquals(InteractionStatus.COMPLETED, interaction.status().orElse(null));
    assertFalse(interaction.outputText().orElse("").isEmpty());
  }

  @Test
  public void testApiVersionInteractionsPostDocumentTextOnly() throws Exception {
    // [START paths['/{api_version}/interactions'].post:document_text_only]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();
    Path path = Path.of("report.pdf");

    // [setup]
    path = Files.createTempDirectory("samples").resolve(path);
    try (InputStream in =
        URI.create("https://www.berkshirehathaway.com/letters/2023ltr.pdf").toURL().openStream()) {
      Files.copy(in, path);
    }
    // [/setup]

    String data = Base64.getEncoder().encodeToString(Files.readAllBytes(path));
    List<Content> content =
        List.of(
            TextContent.builder().text("List the section headings.").build(),
            DocumentContent.builder()
                .data(data)
                .mimeType(DocumentContentMimeType.APPLICATION_PDF)
                // Send the extracted page text, without page images.
                .processing(
                    DocumentProcessing.of(
                        DocumentMediaProcessing.of(
                            DocumentStaticMediaProcessing.builder()
                                .pageOptions(
                                    PageProcessingOptions.builder()
                                        .contentLayers(
                                            List.of(PageProcessingOptionsContentLayer.PAGE_TEXT))
                                        .build())
                                .build())))
                .build());
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .input(InteractionsInput.ofContent(content))
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.outputText().orElse(""));
    // [END paths['/{api_version}/interactions'].post:document_text_only]
    assertEquals(InteractionStatus.COMPLETED, interaction.status().orElse(null));
    assertFalse(interaction.outputText().orElse("").isEmpty());
  }

  @Test
  public void testApiVersionInteractionsPostDocumentResolution() throws Exception {
    // [START paths['/{api_version}/interactions'].post:document_resolution]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();
    Path path = Path.of("report.pdf");

    // [setup]
    path = Files.createTempDirectory("samples").resolve(path);
    try (InputStream in =
        URI.create("https://www.berkshirehathaway.com/letters/2023ltr.pdf").toURL().openStream()) {
      Files.copy(in, path);
    }
    // [/setup]

    String data = Base64.getEncoder().encodeToString(Files.readAllBytes(path));
    List<Content> content =
        List.of(
            TextContent.builder().text("Which pages contain tables?").build(),
            DocumentContent.builder()
                .data(data)
                .mimeType(DocumentContentMimeType.APPLICATION_PDF)
                // Skim the page images at low resolution.
                .resolution(MediaResolution.LOW)
                .processing(
                    DocumentProcessing.of(
                        DocumentMediaProcessing.of(
                            DocumentStaticMediaProcessing.builder()
                                .pageOptions(
                                    PageProcessingOptions.builder()
                                        .contentLayers(
                                            List.of(PageProcessingOptionsContentLayer.PAGE_IMAGE))
                                        .build())
                                .build())))
                .build());
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .input(InteractionsInput.ofContent(content))
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.outputText().orElse(""));
    // [END paths['/{api_version}/interactions'].post:document_resolution]
    assertEquals(InteractionStatus.COMPLETED, interaction.status().orElse(null));
    assertFalse(interaction.outputText().orElse("").isEmpty());
  }

  @Test
  public void testApiVersionInteractionsPostDocumentOffice() throws Exception {
    // [START paths['/{api_version}/interactions'].post:document_office]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();
    Path path = Path.of("demo.docx");

    // [setup]
    path = Files.createTempDirectory("samples").resolve(path);
    try (InputStream in =
        URI.create("https://calibre-ebook.com/downloads/demos/demo.docx").toURL().openStream()) {
      Files.copy(in, path);
    }
    // [/setup]

    String data = Base64.getEncoder().encodeToString(Files.readAllBytes(path));
    List<Content> content =
        List.of(
            TextContent.builder().text("Summarize the first page.").build(),
            DocumentContent.builder()
                .data(data)
                .mimeType(
                    DocumentContentMimeType
                        .APPLICATION_VND_OPENXMLFORMATS_OFFICEDOCUMENT_WORDPROCESSINGML_DOCUMENT)
                .processing(
                    DocumentProcessing.of(
                        DocumentMediaProcessing.of(
                            DocumentStaticMediaProcessing.builder()
                                .pageOptions(
                                    PageProcessingOptions.builder().startPage(1).endPage(1).build())
                                .build())))
                .build());
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .input(InteractionsInput.ofContent(content))
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.outputText().orElse(""));
    // [END paths['/{api_version}/interactions'].post:document_office]
    assertEquals(InteractionStatus.COMPLETED, interaction.status().orElse(null));
    assertFalse(interaction.outputText().orElse("").isEmpty());
  }

  @Test
  public void testApiVersionInteractionsPostDocumentSpreadsheet() throws Exception {
    // [START paths['/{api_version}/interactions'].post:document_spreadsheet]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();
    Path path = Path.of("financials.xlsx");

    // [setup]
    path = Files.createTempDirectory("samples").resolve(path);
    // Direct link for https://go.microsoft.com/fwlink/?LinkID=521962, whose redirect has an
    // unescaped space that Java's URL connection can't follow.
    try (InputStream in =
        URI.create(
                "https://download.microsoft.com/download/1/4/E/"
                    + "14EDED28-6C58-4055-A65C-23B4DA81C4DE/Financial%20Sample.xlsx")
            .toURL()
            .openStream()) {
      Files.copy(in, path);
    }
    // [/setup]

    String data = Base64.getEncoder().encodeToString(Files.readAllBytes(path));
    List<Content> content =
        List.of(
            TextContent.builder().text("Which country has the highest sales?").build(),
            DocumentContent.builder()
                .data(data)
                .mimeType(
                    DocumentContentMimeType
                        .APPLICATION_VND_OPENXMLFORMATS_OFFICEDOCUMENT_SPREADSHEETML_SHEET)
                .processing(
                    DocumentProcessing.of(
                        DocumentMediaProcessing.of(
                            DocumentStaticMediaProcessing.builder()
                                .spreadsheetOptions(
                                    SpreadsheetProcessingOptions.builder()
                                        .sheetIndex(1)
                                        .visibleCells("A1:P50")
                                        .contentLayers(
                                            List.of(
                                                SpreadsheetProcessingOptionsContentLayer.DATA,
                                                SpreadsheetProcessingOptionsContentLayer.FORMULAS))
                                        .build())
                                .build())))
                .build());
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .input(InteractionsInput.ofContent(content))
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params));
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.outputText().orElse(""));
    // [END paths['/{api_version}/interactions'].post:document_spreadsheet]
    assertEquals(InteractionStatus.COMPLETED, interaction.status().orElse(null));
    assertFalse(interaction.outputText().orElse("").isEmpty());
  }

  @Test
  public void testApiVersionInteractionsPostLongDecodeBackground() throws Exception {
    // [START paths['/{api_version}/interactions'].post:long_decode_background]

    Client client = new Client();
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .input(
                InteractionsInput.of(
                    "Write a detailed proof that there are infinitely many prime numbers."))
            .background(true)
            .generationConfig(
                GenerationConfig.builder()
                    .maxOutputTokens(262144)
                    .thinkingLevel(ThinkingLevel.HIGH)
                    .build())
            .build();
    Interaction interaction =
        client.interactions.create(CreateInteractionRequestBody.of(params)).interaction().orElseThrow();

    while (interaction.status().orElse(null) == InteractionStatus.IN_PROGRESS
        || interaction.status().orElse(null) == InteractionStatus.QUEUED) {
      Thread.sleep(5000);
      interaction =
          client
              .interactions
              .get(new GetInteractionByIdRequest(interaction.id().orElseThrow()))
              .interaction()
              .orElseThrow();
    }

    StringBuilder text = new StringBuilder();
    for (Step step : interaction.steps().orElse(Collections.emptyList())) {
      if (step instanceof ModelOutputStep outputStep) {
        for (Content block : outputStep.content().orElse(Collections.emptyList())) {
          if (block instanceof TextContent textContent) {
            textContent.text().ifPresent(text::append);
          }
        }
      }
    }
    System.out.println(text);
    // [END paths['/{api_version}/interactions'].post:long_decode_background]
    assertEquals(InteractionStatus.COMPLETED, interaction.status().orElse(null));
    assertFalse(text.toString().isEmpty());
  }

  @Test
  public void testApiVersionInteractionsPostAutomaticContinuation() throws Exception {
    // [START paths['/{api_version}/interactions'].post:automatic_continuation]

    Client client = new Client();
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .input(
                InteractionsInput.of(
                    "Write a detailed proof that there are infinitely many prime numbers."))
            .generationConfig(
                GenerationConfig.builder()
                    .maxOutputTokens(262144)
                    .thinkingLevel(ThinkingLevel.HIGH)
                    .build())
            .build();
    CreateInteractionResponse response =
        client.interactions.create(CreateInteractionRequestBody.of(params), true);
    Interaction interaction =
        response.interaction().orElseThrow(() -> new RuntimeException("No interaction returned"));
    System.out.println(interaction.outputText().orElse(""));
    // [END paths['/{api_version}/interactions'].post:automatic_continuation]
    assertEquals(InteractionStatus.COMPLETED, interaction.status().orElse(null));
    assertFalse(interaction.outputText().orElse("").isEmpty());
  }

  @Test
  public void testApiVersionInteractionsPostContinuation() throws Exception {
    // [START paths['/{api_version}/interactions'].post:continuation]

    Client client = new Client();
    GenerationConfig genConfig =
        GenerationConfig.builder()
            .maxOutputTokens(262144)
            .thinkingLevel(ThinkingLevel.HIGH)
            .build();
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .input(
                InteractionsInput.of(
                    "Write a detailed proof that there are infinitely many prime numbers."))
            .generationConfig(genConfig)
            .build();
    Interaction interaction =
        client
            .interactions
            .create(CreateInteractionRequestBody.of(params), false)
            .interaction()
            .orElseThrow();
    StringBuilder text = new StringBuilder(interaction.outputText().orElse(""));

    while (interaction.status().orElse(null) == InteractionStatus.REQUIRES_CONTINUATION
        && interaction.continuationToken().isPresent()) {
      CreateModelInteraction nextParams =
          CreateModelInteraction.builder()
              .model("gemini-4-hydrogen")
              .previousInteractionId(interaction.id().orElseThrow())
              .continuationToken(interaction.continuationToken().get())
              .generationConfig(genConfig)
              .build();
      interaction =
          client
              .interactions
              .create(CreateInteractionRequestBody.of(nextParams), false)
              .interaction()
              .orElseThrow();
      text.append(interaction.outputText().orElse(""));
    }
    System.out.println(text);
    // [END paths['/{api_version}/interactions'].post:continuation]
    assertEquals(InteractionStatus.COMPLETED, interaction.status().orElse(null));
    assertFalse(text.toString().isEmpty());
  }

  @Test
  public void testSchemaToolSearchToolSearch() throws Exception {
    // [START components.schemas.ToolSearch:tool_search]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();
    List<Tool> tools =
        List.of(
            new ToolSearch(),
            Function.builder()
                .name("convert_currency")
                .description("Convert an amount from one currency to another.")
                .deferLoading(true)
                .parameters(
                    Map.of(
                        "type",
                        "object",
                        "properties",
                        Map.of(
                            "amount", Map.of("type", "number"),
                            "to", Map.of("type", "string")),
                        "required",
                        List.of("amount", "to")))
                .build());
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .input(InteractionsInput.of("Convert 100 USD to EUR."))
            .tools(tools)
            .build();
    Interaction interaction =
        client.interactions.create(CreateInteractionRequestBody.of(params)).interaction().orElseThrow();
    for (Step step : interaction.steps().orElse(List.of())) {
      System.out.println(step.getClass().getSimpleName());
    }
    // [END components.schemas.ToolSearch:tool_search]
    assertFalse(interaction.steps().orElse(List.of()).isEmpty());
  }

  @Test
  public void testApiVersionInteractionsPostToolSearch() throws Exception {
    // [START paths['/{api_version}/interactions'].post:tool_search]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();
    List<Tool> tools =
        List.of(
            new ToolSearch(),
            Function.builder()
                .name("convert_currency")
                .description("Convert an amount from one currency to another.")
                .deferLoading(true)
                .parameters(
                    Map.of(
                        "type",
                        "object",
                        "properties",
                        Map.of(
                            "amount", Map.of("type", "number"),
                            "to", Map.of("type", "string")),
                        "required",
                        List.of("amount", "to")))
                .build(),
            MCPServer.builder()
                .name("weather_service")
                .url("https://gemini-api-demos.uc.r.appspot.com/mcp")
                .deferLoading(true)
                .build());
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-hydrogen")
            .input(
                InteractionsInput.of(
                    "Check the temperature in London and convert 100 USD to EUR."))
            .tools(tools)
            .build();
    Interaction interaction =
        client.interactions.create(CreateInteractionRequestBody.of(params)).interaction().orElseThrow();
    for (Step step : interaction.steps().orElse(List.of())) {
      System.out.println(step.getClass().getSimpleName());
    }
    // [END paths['/{api_version}/interactions'].post:tool_search]
    assertFalse(interaction.steps().orElse(List.of()).isEmpty());
  }

  @Test
  public void testApiVersionInteractionsPostThinking() throws Exception {
    // [START paths['/{api_version}/interactions'].post:thinking]

    Client client = new Client();
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-4-neon")
            .input(
                InteractionsInput.of(
                    "Audit a distributed payment retry queue for race conditions and summarize"
                        + " the lock acquisition invariants."))
            .generationConfig(
                GenerationConfig.builder()
                    .thinkingLevel(ThinkingLevel.XHIGH)
                    .thinkingSummaries(ThinkingSummaries.AUTO)
                    .build())
            .build();
    Interaction interaction =
        client.interactions.create(CreateInteractionRequestBody.of(params)).interaction().orElseThrow();
    for (Step step : interaction.steps().orElse(Collections.emptyList())) {
      if (step instanceof ThoughtStep thoughtStep) {
        for (ThoughtSummaryContent block : thoughtStep.summary().orElse(Collections.emptyList())) {
          if (block instanceof TextContent textContent) {
            textContent.text().ifPresent(System.out::println);
          }
        }
      }
    }
    System.out.println(interaction.outputText().orElse(""));
    // [END paths['/{api_version}/interactions'].post:thinking]
    assertEquals(InteractionStatus.COMPLETED, interaction.status().orElse(null));
    assertFalse(interaction.outputText().orElse("").isEmpty());
  }

  @Test
  public void testApiVersionInteractionsPostAntigravityModel() throws Exception {
    // [START paths['/{api_version}/interactions'].post:antigravity_model]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();
    CreateAgentInteraction params =
        CreateAgentInteraction.builder()
            .agent(AgentOption.of("antigravity-preview-09-2026"))
            .input(
                InteractionsInput.of(
                    "Summarize the key differences between functional and object-oriented"
                        + " programming."))
            .environment(CreateAgentInteractionEnvironment.of("remote"))
            .agentConfig(AntigravityAgentConfig.builder().model("gemini-4-carbon").build())
            .build();
    Interaction interaction =
        client.interactions.create(CreateInteractionRequestBody.of(params)).interaction().orElseThrow();
    System.out.println(interaction.outputText().orElse(""));
    // [END paths['/{api_version}/interactions'].post:antigravity_model]
    assertEquals(InteractionStatus.COMPLETED, interaction.status().orElse(null));
    assertFalse(interaction.outputText().orElse("").isEmpty());
  }

  @Test
  public void testApiVersionInteractionsPostImageGeneration() throws Exception {
    // [START paths['/{api_version}/interactions'].post:image_generation]

    Client client = new Client();
    Path path = Path.of("generated_image.png");

    // [setup]
    path = Files.createTempDirectory("samples").resolve(path);
    // [/setup]

    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-nano-banana-3")
            .input(
                InteractionsInput.of(
                    "Create a picture of a nano banana dish in a fancy restaurant with a Gemini"
                        + " theme."))
            .build();
    Interaction interaction =
        client.interactions.create(CreateInteractionRequestBody.of(params)).interaction().orElseThrow();
    if (interaction.outputImage().flatMap(ImageContent::data).isPresent()) {
      byte[] imageBytes =
          Base64.getDecoder().decode(interaction.outputImage().flatMap(ImageContent::data).get());
      Files.write(path, imageBytes);
    }
    // [END paths['/{api_version}/interactions'].post:image_generation]
    assertEquals(InteractionStatus.COMPLETED, interaction.status().orElse(null));
    assertTrue(interaction.outputImage().isPresent());
  }

  @Test
  public void testApiVersionInteractionsPostSpeechGeneration() throws Exception {
    // [START paths['/{api_version}/interactions'].post:speech_generation]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();
    Path path = Path.of("out.wav");

    // [setup]
    path = Files.createTempDirectory("samples").resolve(path);
    // [/setup]

    List<Annotation> annotations =
        List.of(SpeechAnnotation.builder().style("cheerful and friendly").build());
    List<Step> steps =
        List.of(
            UserInputStep.builder()
                .content(
                    List.of(
                        TextContent.builder()
                            .text("Have a wonderful day!")
                            .annotations(annotations)
                            .build()))
                .build());
    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-3.8-flash-tts")
            .input(InteractionsInput.ofStep(steps))
            .responseFormat(
                CreateModelInteractionResponseFormat.of(
                    ResponseFormat.of(AudioResponseFormat.builder().build())))
            .generationConfig(
                GenerationConfig.builder()
                    .speechConfig(
                        SpeechConfigUnion.of(
                            List.of(SpeechConfig.builder().voice("Kore").build())))
                    .build())
            .build();
    Interaction interaction =
        client.interactions.create(CreateInteractionRequestBody.of(params)).interaction().orElseThrow();
    if (interaction.outputAudio().flatMap(AudioContent::data).isPresent()) {
      byte[] audioBytes =
          Base64.getDecoder().decode(interaction.outputAudio().flatMap(AudioContent::data).get());
      Files.write(path, audioBytes);
    }
    // [END paths['/{api_version}/interactions'].post:speech_generation]
    assertEquals(InteractionStatus.COMPLETED, interaction.status().orElse(null));
    assertTrue(interaction.outputAudio().isPresent());
  }

  @Test
  public void testApiVersionInteractionsPostVideoGeneration() throws Exception {
    // [START paths['/{api_version}/interactions'].post:video_generation]

    Client client =
        Client.builder().httpOptions(HttpOptions.builder().apiVersion("v1beta").build()).build();
    Path path = Path.of("marble.mp4");

    // [setup]
    path = Files.createTempDirectory("samples").resolve(path);
    // [/setup]

    CreateModelInteraction params =
        CreateModelInteraction.builder()
            .model("gemini-omni-1.2-flash")
            .input(
                InteractionsInput.of(
                    "A marble rolling fast on a chain reaction style track, continuous smooth"
                        + " shot."))
            .build();
    Interaction interaction =
        client.interactions.create(CreateInteractionRequestBody.of(params)).interaction().orElseThrow();
    if (interaction.outputVideo().flatMap(VideoContent::data).isPresent()) {
      byte[] videoBytes =
          Base64.getDecoder().decode(interaction.outputVideo().flatMap(VideoContent::data).get());
      Files.write(path, videoBytes);
    }
    // [END paths['/{api_version}/interactions'].post:video_generation]
    assertEquals(InteractionStatus.COMPLETED, interaction.status().orElse(null));
    assertTrue(interaction.outputVideo().isPresent());
  }
}
