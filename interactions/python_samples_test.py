# Copyright 2026 Google LLC
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

"""Tests and code samples for Gemini Interactions API in Python."""

# pylint: disable=g-import-not-at-top,line-too-long,invalid-name

import contextlib

from absl.testing import absltest
from absl.testing import parameterized


class PythonSamplesTest(parameterized.TestCase):

  def test_api_version_agents_get_list(self):
    # [START paths['/{api_version}/agents'].get:list]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})
    response = client.agents.list()
    for agent in response.agents or []:
      print(agent.id)
    # [END paths['/{api_version}/agents'].get:list]

  def test_api_version_agents_post_create(self):
    # [START paths['/{api_version}/agents'].post:create]
    import uuid
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})
    agent = client.agents.create(
        id=f"research-assistant-{uuid.uuid4().hex[:8]}",
        base_agent="antigravity-preview-09-2026",
        description="A helpful research assistant.",
        system_instruction="You are a helpful research assistant.",
        base_environment="remote",
        tools=[{"type": "google_search"}],
    )
    print(agent.id)

    # [cleanup]
    client.agents.delete(agent.id)
    # [/cleanup]
    # [END paths['/{api_version}/agents'].post:create]

  def test_api_version_agents_post_with_sources(self):
    # [START paths['/{api_version}/agents'].post:with_sources]
    import uuid
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})
    agent = client.agents.create(
        id=f"data-analyst-{uuid.uuid4().hex[:8]}",
        base_agent="antigravity-preview-09-2026",
        system_instruction=(
            "You are a data analyst. Always include visualizations and export"
            " results as PDF."
        ),
        base_environment={
            "type": "remote",
            "sources": [
                {
                    "type": "inline",
                    "target": ".agents/AGENTS.md",
                    "content": (
                        "Always use matplotlib for charts. Include a summary"
                        " table in every report."
                    ),
                },
                {
                    "type": "repository",
                    "source": "https://github.com/my-org/analysis-templates",
                    "target": "/workspace/templates",
                },
            ],
        },
    )
    print(f"Created agent: {agent.id}")

    # [cleanup]
    client.agents.delete(agent.id)
    # [/cleanup]
    # [END paths['/{api_version}/agents'].post:with_sources]

  def test_api_version_agents_post_fork_from_env(self):
    # [START paths['/{api_version}/agents'].post:fork_from_env]
    import uuid
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})

    # Step 1: Set up the environment interactively.
    interaction = client.interactions.create(
        agent="antigravity-preview-09-2026",
        input="Write a basic Hello World template to /workspace/template.py.",
        environment="remote",
    )

    # Step 2: Fork that environment into a named agent.
    agent_id = f"my-data-analyst-{uuid.uuid4().hex[:8]}"
    agent = client.agents.create(
        id=agent_id,
        base_agent="antigravity-preview-09-2026",
        system_instruction=(
            "You are a data analyst. Use the template at /workspace/template.py"
            " for all reports."
        ),
        base_environment=interaction.environment_id,
    )
    print(f"Forked agent: {agent.id}")

    # [cleanup]
    client.agents.delete(agent.id)
    # [/cleanup]
    # [END paths['/{api_version}/agents'].post:fork_from_env]

  def test_api_version_agents_id_delete_delete(self):
    # [START paths['/{api_version}/agents/{id}'].delete:delete]
    import uuid
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})

    # [setup]
    agent_id = f"delete-test-{uuid.uuid4().hex[:8]}"
    client.agents.create(
        id=agent_id,
        base_agent="antigravity-preview-09-2026",
        description="Temporary agent for deletion.",
        base_environment="remote",
    )
    # [/setup]

    client.agents.delete(agent_id)
    print("Agent deleted successfully.")
    # [END paths['/{api_version}/agents/{id}'].delete:delete]

  def test_api_version_agents_id_get_get(self):
    # [START paths['/{api_version}/agents/{id}'].get:get]
    import uuid
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})

    # [setup]
    agent_id = f"test-agent-{uuid.uuid4().hex[:8]}"
    client.agents.create(
        id=agent_id,
        base_agent="antigravity-preview-09-2026",
        description="A test agent.",
        base_environment="remote",
    )
    # [/setup]

    agent = client.agents.get(agent_id)
    print(agent.id)

    # [cleanup]
    client.agents.delete(agent.id)
    # [/cleanup]
    # [END paths['/{api_version}/agents/{id}'].get:get]

  def test_api_version_environments_get_list(self):
    # [START paths['/{api_version}/environments'].get:list]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})
    response = client.environments.list()
    for environment in response.environments or []:
      print(environment.id)
    # [END paths['/{api_version}/environments'].get:list]

  def test_api_version_environments_post_create(self):
    # [START paths['/{api_version}/environments'].post:create]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})
    environment = client.environments.create(
        sources=[{
            "type": "inline",
            "target": "main.py",
            "content": "print('Hello, World!')",
        }]
    )
    print(environment.id)

    # [cleanup]
    client.environments.delete(id=environment.id)
    # [/cleanup]
    # [END paths['/{api_version}/environments'].post:create]

  def test_api_version_environments_post_copy(self):
    # [START paths['/{api_version}/environments'].post:copy]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})

    # [setup]
    source_env = client.environments.create(
        sources=[{
            "type": "inline",
            "target": "main.py",
            "content": "print('Hello')",
        }]
    )
    # [/setup]

    environment = client.environments.create(
        from_environment=source_env.id,
    )
    print(environment.id)

    # [cleanup]
    client.environments.delete(id=environment.id)
    client.environments.delete(id=source_env.id)
    # [/cleanup]
    # [END paths['/{api_version}/environments'].post:copy]

  def test_api_version_environments_environment_files_path_get_list_files(self):
    # [START paths['/{api_version}/environments/{environment}/files/{path}'].get:list_files]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})

    # [setup]
    created = client.environments.create(
        sources=[{
            "type": "inline",
            "target": "src/main.py",
            "content": "print('Hello')",
        }]
    )
    # [/setup]

    response = client.environments.files.list(
        environment=created.id,
        path="src",
    )
    for file in response.files or []:
      print(file.name, file.type, file.size_bytes)

    # [cleanup]
    client.environments.delete(id=created.id)
    # [/cleanup]
    # [END paths['/{api_version}/environments/{environment}/files/{path}'].get:list_files]

  def test_api_version_environments_environment_files_path_get_get_file(self):
    # [START paths['/{api_version}/environments/{environment}/files/{path}'].get:get_file]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})

    # [setup]
    created = client.environments.create(
        sources=[
            {"type": "inline", "target": "main.py", "content": "print('Hello')"}
        ]
    )
    # [/setup]

    response = client.environments.files.get(
        environment=created.id,
        path="main.py",
    )
    for file in response.files or []:
      print(file.name, file.size_bytes)

    # [cleanup]
    client.environments.delete(id=created.id)
    # [/cleanup]
    # [END paths['/{api_version}/environments/{environment}/files/{path}'].get:get_file]

  def test_api_version_environments_environment_files_path_get_download_file(
      self,
  ):
    # [START paths['/{api_version}/environments/{environment}/files/{path}'].get:download_file]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})

    # [setup]
    created = client.environments.create(
        sources=[{
            "type": "inline",
            "target": "src/main.py",
            "content": "print('Hello')",
        }]
    )
    # [/setup]

    content = client.environments.files.download(
        environment=created.id,
        path="src/main.py",
    )
    print(content.decode("utf-8"))

    # [cleanup]
    client.environments.delete(id=created.id)
    # [/cleanup]
    # [END paths['/{api_version}/environments/{environment}/files/{path}'].get:download_file]

  def test_api_version_environments_id_delete_delete(self):
    # [START paths['/{api_version}/environments/{id}'].delete:delete]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})

    # [setup]
    created = client.environments.create(
        sources=[
            {"type": "inline", "target": "main.py", "content": "print('Hello')"}
        ]
    )
    # [/setup]

    client.environments.delete(id=created.id)
    print("Environment deleted successfully.")
    # [END paths['/{api_version}/environments/{id}'].delete:delete]

  def test_api_version_environments_id_get_get(self):
    # [START paths['/{api_version}/environments/{id}'].get:get]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})

    # [setup]
    created = client.environments.create(
        sources=[
            {"type": "inline", "target": "main.py", "content": "print('Hello')"}
        ]
    )
    # [/setup]

    environment = client.environments.get(id=created.id)
    print(environment.id)

    # [cleanup]
    client.environments.delete(id=created.id)
    # [/cleanup]
    # [END paths['/{api_version}/environments/{id}'].get:get]

  def test_api_version_interactions_post_simple(self):
    # [START paths['/{api_version}/interactions'].post:simple]
    from google import genai

    client = genai.Client()
    interaction = client.interactions.create(
        model="gemini-4-hydrogen",
        input="Hello, how are you?",
    )
    print(interaction.output_text)
    # [END paths['/{api_version}/interactions'].post:simple]

  def test_api_version_interactions_post_multi_turn(self):
    # [START paths['/{api_version}/interactions'].post:multi_turn]
    from google import genai

    client = genai.Client()
    response = client.interactions.create(
        model="gemini-4-hydrogen",
        input=[
            {
                "type": "user_input",
                "content": [{"type": "text", "text": "Hello!"}],
            },
            {
                "type": "model_output",
                "content": [{
                    "type": "text",
                    "text": "Hi there! How can I help you today?",
                }],
            },
            {
                "type": "user_input",
                "content": [
                    {"type": "text", "text": "What is the capital of France?"}
                ],
            },
        ],
    )
    print(response.output_text)
    # [END paths['/{api_version}/interactions'].post:multi_turn]

  def test_api_version_interactions_post_multimodal_image(self):
    # [START paths['/{api_version}/interactions'].post:multimodal_image]
    from google import genai

    client = genai.Client()
    response = client.interactions.create(
        model="gemini-4-hydrogen",
        input=[
            {"type": "text", "text": "What is in this picture?"},
            {
                "type": "image",
                "data": "BASE64_ENCODED_IMAGE",
                "mime_type": "image/png",
            },
        ],
    )
    print(response.output_text)
    # [END paths['/{api_version}/interactions'].post:multimodal_image]

  def test_api_version_interactions_post_function_calling(self):
    # [START paths['/{api_version}/interactions'].post:function_calling]
    from google import genai

    client = genai.Client()
    response = client.interactions.create(
        model="gemini-4-hydrogen",
        tools=[{
            "type": "function",
            "name": "get_weather",
            "description": "Get the current weather in a given location",
            "parameters": {
                "type": "object",
                "properties": {
                    "location": {
                        "type": "string",
                        "description": (
                            "The city and state, e.g. San Francisco, CA"
                        ),
                    }
                },
                "required": ["location"],
            },
        }],
        input="What is the weather like in Boston, MA?",
    )
    print(response.steps[-1])
    # [END paths['/{api_version}/interactions'].post:function_calling]

  def test_api_version_interactions_post_deep_research(self):
    # [START paths['/{api_version}/interactions'].post:deep_research]
    from google import genai

    client = genai.Client()
    interaction = client.interactions.create(
        agent="deep-research-preview-04-2026",
        input="find a cure to cancer",
        background=True,
    )
    print(interaction.status)
    # [END paths['/{api_version}/interactions'].post:deep_research]

  def test_api_version_interactions_post_antigravity(self):
    # [START paths['/{api_version}/interactions'].post:antigravity]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})
    interaction = client.interactions.create(
        agent="antigravity-preview-09-2026",
        input=(
            "Read Hacker News, summarize the top 5 stories, and save results as"
            " a markdown file."
        ),
        environment="remote",
    )
    print(interaction.output_text)
    # [END paths['/{api_version}/interactions'].post:antigravity]

  def test_api_version_interactions_post_reuse_env(self):
    # [START paths['/{api_version}/interactions'].post:reuse_env]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})

    # Step 1: Create an interaction with a fresh remote environment.
    interaction = client.interactions.create(
        agent="antigravity-preview-09-2026",
        input="Write a hello world script at /workspace/hello.py.",
        environment="remote",
    )
    print(f"Environment ID: {interaction.environment_id}")

    # Step 2: Reuse the same environment in a follow-up interaction.
    interaction_2 = client.interactions.create(
        agent="antigravity-preview-09-2026",
        input="Modify the script to accept a name argument and greet the user.",
        environment=interaction.environment_id,
        previous_interaction_id=interaction.id,
    )
    print(interaction_2.output_text)
    # [END paths['/{api_version}/interactions'].post:reuse_env]

  def test_api_version_interactions_post_with_sources(self):
    # [START paths['/{api_version}/interactions'].post:with_sources]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})
    interaction = client.interactions.create(
        agent="antigravity-preview-09-2026",
        input="List all files under /workspace and summarize what you find.",
        environment={
            "type": "remote",
            "sources": [
                {
                    "type": "repository",
                    "source": "https://github.com/octocat/Spoon-Knife",
                    "target": "/workspace/repo",
                },
                {
                    "type": "inline",
                    "content": "Focus on Python files only.",
                    "target": "/workspace/notes.txt",
                },
            ],
        },
    )
    print(interaction.output_text)
    # [END paths['/{api_version}/interactions'].post:with_sources]

  def test_api_version_interactions_post_custom_agent(self):
    # [START paths['/{api_version}/interactions'].post:custom_agent]
    import uuid
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})

    # Step 1: Create a custom agent.
    agent_id = f"code-reviewer-{uuid.uuid4().hex[:8]}"
    client.agents.create(
        id=agent_id,
        base_agent="antigravity-preview-09-2026",
        system_instruction=(
            "You are a senior code reviewer. Check every file for bugs, style"
            " issues, and security vulnerabilities."
        ),
        base_environment={
            "type": "remote",
            "sources": [{
                "type": "repository",
                "source": "https://github.com/octocat/Spoon-Knife",
                "target": "/workspace/repo",
            }],
        },
    )

    # Step 2: Use the custom agent.
    result = client.interactions.create(
        agent=agent_id,
        input=(
            "Review the latest changes in /workspace/repo/src and file a"
            " summary."
        ),
        environment="remote",
    )
    print(result.output_text)

    # [cleanup]
    client.agents.delete(agent_id)
    # [/cleanup]
    # [END paths['/{api_version}/interactions'].post:custom_agent]

  def test_api_version_interactions_id_delete_delete(self):
    # [START paths['/{api_version}/interactions/{id}'].delete:delete]
    from google import genai

    client = genai.Client()

    # [setup]
    created = client.interactions.create(
        model="gemini-4-hydrogen",
        input="Hello",
    )
    # [/setup]

    client.interactions.delete(id=created.id)
    print("Interaction deleted successfully.")
    # [END paths['/{api_version}/interactions/{id}'].delete:delete]

  def test_api_version_interactions_id_get_get(self):
    # [START paths['/{api_version}/interactions/{id}'].get:get]
    from google import genai

    client = genai.Client()

    # [setup]
    created = client.interactions.create(
        model="gemini-4-hydrogen", input="Say hello."
    )
    # [/setup]

    interaction = client.interactions.get(id=created.id)
    print(interaction.status)
    # [END paths['/{api_version}/interactions/{id}'].get:get]

  def test_api_version_interactions_id_cancel_post_cancel(self):
    # [START paths['/{api_version}/interactions/{id}/cancel'].post:cancel]
    from google import genai

    client = genai.Client()

    # Start a background interaction so it stays in-progress.
    created = client.interactions.create(
        model="gemini-4-hydrogen",
        input="Write a long essay about the history of computing.",
        tools=[{"type": "computer_use"}],
        background=True,
    )

    # Cancel the in-progress interaction.
    interaction = client.interactions.cancel(id=created.id)
    print(interaction.status)
    # [END paths['/{api_version}/interactions/{id}/cancel'].post:cancel]

  def test_schema_CodeExecution_code_execution(self):
    # [START components.schemas.CodeExecution:code_execution]
    from google import genai

    client = genai.Client()
    response = client.interactions.create(
        model="gemini-4-hydrogen",
        tools=[{"type": "code_execution"}],
        input="Calculate the first 10 Fibonacci numbers",
    )
    print(response.output_text)
    # [END components.schemas.CodeExecution:code_execution]

  def test_schema_ComputerUse_computer_use(self):
    # [START components.schemas.ComputerUse:computer_use]
    from google import genai

    client = genai.Client()
    response = client.interactions.create(
        model="gemini-4-hydrogen",
        tools=[{"type": "computer_use"}],
        input="Find a flight to Tokyo",
    )
    print(response.output_text)
    # [END components.schemas.ComputerUse:computer_use]

  def test_schema_FileSearch_file_search(self):
    # [START components.schemas.FileSearch:file_search]
    from google import genai

    client = genai.Client()

    # Create a file search store so we have a valid one to use.
    store = client.file_search_stores.create()

    response = client.interactions.create(
        model="gemini-4-hydrogen",
        tools=[
            {"type": "file_search", "file_search_store_names": [store.name]}
        ],
        input="What documents are available?",
    )
    print(response.output_text)

    # [cleanup]
    client.file_search_stores.delete(name=store.name)
    # [/cleanup]
    # [END components.schemas.FileSearch:file_search]

  def test_schema_Function_function_calling(self):
    # [START components.schemas.Function:function_calling]
    from google import genai

    client = genai.Client()
    response = client.interactions.create(
        model="gemini-4-hydrogen",
        tools=[{
            "type": "function",
            "name": "get_weather",
            "description": "Get the current weather in a given location",
            "parameters": {
                "type": "object",
                "properties": {
                    "location": {
                        "type": "string",
                        "description": (
                            "The city and state, e.g. San Francisco, CA"
                        ),
                    }
                },
                "required": ["location"],
            },
        }],
        input="What is the weather like in Boston?",
    )
    print(response.steps[-1])
    # [END components.schemas.Function:function_calling]

  def test_schema_GoogleMaps_google_maps(self):
    # [START components.schemas.GoogleMaps:google_maps]
    from google import genai

    client = genai.Client()
    response = client.interactions.create(
        model="gemini-4-hydrogen",
        tools=[
            {"type": "google_maps", "latitude": 37.7749, "longitude": -122.4194}
        ],
        input="What is the best food near me?",
    )
    print(response.output_text)
    # [END components.schemas.GoogleMaps:google_maps]

  def test_schema_GoogleSearch_google_search(self):
    # [START components.schemas.GoogleSearch:google_search]
    from google import genai

    client = genai.Client()
    response = client.interactions.create(
        model="gemini-4-hydrogen",
        tools=[{"type": "google_search"}],
        input="Who is the current president of France?",
    )
    print(response.output_text)
    # [END components.schemas.GoogleSearch:google_search]

  def test_schema_McpServer_mcp_server(self):
    # [START components.schemas.McpServer:mcp_server]
    from google import genai

    client = genai.Client()
    response = client.interactions.create(
        model="gemini-4-hydrogen",
        tools=[{
            "type": "mcp_server",
            "name": "weather_service",
            "url": "https://gemini-api-demos.uc.r.appspot.com/mcp",
        }],
        input="Today is 12-05-2025, what is the temperature today in London?",
    )
    print(response.output_text)
    # [END components.schemas.McpServer:mcp_server]

  def test_schema_UrlContext_url_context(self):
    # [START components.schemas.UrlContext:url_context]
    from google import genai

    client = genai.Client()
    response = client.interactions.create(
        model="gemini-4-hydrogen",
        tools=[{"type": "url_context"}],
        input="Summarize https://www.example.com",
    )
    print(response.output_text)
    # [END components.schemas.UrlContext:url_context]

  def test_api_version_voices_get_list(self):
    # [START paths['/{api_version}/voices'].get:list]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})
    response = client.voices.list()
    for voice in response.voices or []:
      print(voice.id, voice.display_name)
    # [END paths['/{api_version}/voices'].get:list]

  def test_api_version_voices_post_create(self):
    # [START paths['/{api_version}/voices'].post:create]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})
    voice = client.voices.create(
        store=True,
        voice={
            "type": "prompted",
            "display_name": "Warm Narrator",
            "language_code": "en-US",
            "prompted": {
                "input": "A warm, friendly narrator voice with a calm pace.",
            },
        },
    )
    print(voice.id)

    # [cleanup]
    if voice.id:
      client.voices.delete(id=voice.id)
    # [/cleanup]
    # [END paths['/{api_version}/voices'].post:create]

  def test_api_version_voices_voicesid_get_get(self):
    # [START paths['/{api_version}/voices/{voicesId}'].get:get]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})
    voice = client.voices.get(id="voice_abc123")
    print(voice.id, voice.display_name)
    # [END paths['/{api_version}/voices/{voicesId}'].get:get]

  def test_api_version_voices_voicesid_delete_delete(self):
    # [START paths['/{api_version}/voices/{voicesId}'].delete:delete]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})
    client.voices.delete(id="voice_abc123")
    # [END paths['/{api_version}/voices/{voicesId}'].delete:delete]

  def test_api_version_triggers_post_create(self):
    # [START paths['/{api_version}/triggers'].post:create]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})
    trigger = client.triggers.create(
        schedule="0 9 * * *",
        time_zone="America/New_York",
        interaction={
            "agent": "antigravity-preview-09-2026",
            "input": "Summarize top news stories.",
            "environment": "remote",
        },
    )
    print(trigger.id, trigger.interaction.agent)

    # [cleanup]
    if trigger.id:
      client.triggers.delete(id=trigger.id)
    # [/cleanup]
    # [END paths['/{api_version}/triggers'].post:create]

  def test_api_version_decisions_post_noul(self):
    # [START paths['/{api_version}/decisions'].post:noul]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})
    response = client.decisions.create(
        model="gemini-decision-2",
        input=(
            "Customer message: Hi, I was charged twice for my monthly"
            " subscription this morning. Can you refund the duplicate charge?"
        ),
        questions={
            "needs_billing_refund": {
                "type": "noul",
                "instructions": (
                    "Determine whether the customer is requesting a billing"
                    " refund."
                ),
                "criteria": {
                    "true_description": (
                        "The customer explicitly asks for a refund or reversal"
                        " of a charge."
                    ),
                    "false_description": (
                        "The customer is asking a general question or reporting"
                        " a non-billing issue."
                    ),
                },
            },
        },
    )
    if response.answers:
      answer = response.answers["needs_billing_refund"]
      if answer.type == "noul":
        print(f"P(true)={answer.noul}, confidence={answer.confidence}")
    # [END paths['/{api_version}/decisions'].post:noul]
    self.assertIsNotNone(response.answers)
    assert response.answers is not None
    answer = response.answers["needs_billing_refund"]
    self.assertEqual(answer.type, "noul")
    assert answer.type == "noul"
    self.assertGreater(answer.noul, 0.5)
    self.assertGreater(answer.confidence, 0.5)

  def test_api_version_decisions_post_choice(self):
    # [START paths['/{api_version}/decisions'].post:choice]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})
    response = client.decisions.create(
        model="gemini-decision-2",
        input=(
            "Customer message: Every time I click Export to PDF, the app"
            " freezes and crashes with error code 504."
        ),
        questions={
            "ticket_route": {
                "type": "choice",
                "instructions": (
                    "Route the support ticket to the most appropriate team."
                ),
                "criteria": {
                    "billing": (
                        "Invoices, charges, refunds, or subscription plan"
                        " changes."
                    ),
                    "technical_support": (
                        "Bugs, crashes, errors, or product functionality"
                        " issues."
                    ),
                    "account_access": (
                        "Login, password reset, or two-factor authentication"
                        " issues."
                    ),
                },
            },
        },
    )
    if response.answers:
      answer = response.answers["ticket_route"]
      if answer.type == "choice":
        print(
            f"choice={answer.choice}, confidence={answer.confidence},"
            f" probabilities={answer.probabilities}"
        )
    # [END paths['/{api_version}/decisions'].post:choice]
    self.assertIsNotNone(response.answers)
    assert response.answers is not None
    answer = response.answers["ticket_route"]
    self.assertEqual(answer.type, "choice")
    assert answer.type == "choice"
    self.assertEqual(answer.choice, "technical_support")
    self.assertIn("technical_support", answer.probabilities)

  def test_api_version_decisions_post_score(self):
    # [START paths['/{api_version}/decisions'].post:score]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})
    response = client.decisions.create(
        model="gemini-decision-2",
        input=(
            "Draft reply: Duplicate charge refunded ($19.99) to your Visa"
            " ending in 4242. It will appear on your statement within 3-5"
            " business days."
        ),
        questions={
            "clarity": {
                "type": "score",
                "instructions": (
                    "Score the clarity and actionability of the customer"
                    " support reply."
                ),
                "criteria": [
                    "Unclear, confusing, or missing key details.",
                    "Partially clear, but leaves important questions unanswered.",
                    "Clear, concise, and gives concrete details and timeline.",
                ],
            },
        },
    )
    if response.answers:
      answer = response.answers["clarity"]
      if answer.type == "score":
        print(
            f"score={answer.score}, confidence={answer.confidence},"
            f" probabilities={answer.probabilities}"
        )
    # [END paths['/{api_version}/decisions'].post:score]
    self.assertIsNotNone(response.answers)
    assert response.answers is not None
    answer = response.answers["clarity"]
    self.assertEqual(answer.type, "score")
    assert answer.type == "score"
    self.assertGreater(answer.score, 1.0)
    self.assertLen(answer.probabilities, 3)

  def test_api_version_decisions_post_batch(self):
    # [START paths['/{api_version}/decisions'].post:batch]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})
    response = client.decisions.create(
        model="gemini-decision-2",
        input=(
            "Customer message: Production API requests have been failing with"
            " 503 errors for the past 20 minutes, blocking all checkout"
            " traffic!"
        ),
        questions={
            "is_outage": {
                "type": "noul",
                "instructions": (
                    "Determine whether the customer is reporting an active"
                    " production outage."
                ),
            },
            "priority": {
                "type": "choice",
                "instructions": "Select the incident priority level.",
                "criteria": {
                    "p1_critical": (
                        "Production outage blocking core business traffic."
                    ),
                    "p2_high": (
                        "Major feature degraded with a workaround available."
                    ),
                    "p3_normal": "Minor bug or general question.",
                },
            },
            "urgency": {
                "type": "score",
                "instructions": "Rate the urgency of immediate escalation.",
                "criteria": [
                    "Routine inquiry, standard SLA.",
                    "Time-sensitive issue needing same-day follow-up.",
                    "Immediate escalation required for active production impact.",
                ],
            },
        },
    )
    for question_id, answer in (response.answers or {}).items():
      if answer.type == "noul":
        print(f"{question_id}: P(true)={answer.noul}")
      elif answer.type == "choice":
        print(f"{question_id}: choice={answer.choice}")
      elif answer.type == "score":
        print(f"{question_id}: score={answer.score}")
    # [END paths['/{api_version}/decisions'].post:batch]
    self.assertIsNotNone(response.answers)
    assert response.answers is not None
    self.assertCountEqual(
        response.answers.keys(), ["is_outage", "priority", "urgency"]
    )
    outage = response.answers["is_outage"]
    assert outage.type == "noul"
    self.assertGreater(outage.noul, 0.5)
    priority = response.answers["priority"]
    assert priority.type == "choice"
    self.assertEqual(priority.choice, "p1_critical")
    urgency = response.answers["urgency"]
    assert urgency.type == "score"
    self.assertGreater(urgency.score, 1.0)


class DocumentProcessingSamplesTest(parameterized.TestCase):
  """Samples for document processing options (go/genai-api-rfc-201)."""

  def setUp(self):
    super().setUp()
    # The samples read and write files relative to the working directory.
    self.enter_context(contextlib.chdir(self.create_tempdir().full_path))

  def test_api_version_interactions_post_document(self):
    # [START paths['/{api_version}/interactions'].post:document]
    import pathlib
    from google import genai

    # [setup]
    import urllib.request

    urllib.request.urlretrieve(
        "https://www.berkshirehathaway.com/letters/2023ltr.pdf", "report.pdf"
    )
    # [/setup]

    client = genai.Client()
    interaction = client.interactions.create(
        model="gemini-4-hydrogen",
        input=[
            {"type": "text", "text": "Summarize this document."},
            {
                "type": "document",
                "data": pathlib.Path("report.pdf"),
                "mime_type": "application/pdf",
            },
        ],
    )
    print(interaction.output_text)
    # [END paths['/{api_version}/interactions'].post:document]
    self.assertEqual(interaction.status, "completed")
    self.assertNotEmpty(interaction.output_text)

  def test_api_version_interactions_post_document_page_range(self):
    # [START paths['/{api_version}/interactions'].post:document_page_range]
    import pathlib
    from google import genai

    # [setup]
    import urllib.request

    urllib.request.urlretrieve(
        "https://www.berkshirehathaway.com/letters/2023ltr.pdf", "report.pdf"
    )
    # [/setup]

    client = genai.Client(http_options={"api_version": "v1beta"})
    interaction = client.interactions.create(
        model="gemini-4-hydrogen",
        input=[
            {"type": "text", "text": "Summarize these pages."},
            {
                "type": "document",
                "data": pathlib.Path("report.pdf"),
                "mime_type": "application/pdf",
                # Only send pages 2 through 3 (1-indexed, inclusive).
                "processing": {
                    "type": "static",
                    "page_options": {"start_page": 2, "end_page": 3},
                },
            },
        ],
    )
    print(interaction.output_text)
    # [END paths['/{api_version}/interactions'].post:document_page_range]
    self.assertEqual(interaction.status, "completed")
    self.assertNotEmpty(interaction.output_text)

  def test_api_version_interactions_post_document_text_only(self):
    # [START paths['/{api_version}/interactions'].post:document_text_only]
    import pathlib
    from google import genai

    # [setup]
    import urllib.request

    urllib.request.urlretrieve(
        "https://www.berkshirehathaway.com/letters/2023ltr.pdf", "report.pdf"
    )
    # [/setup]

    client = genai.Client(http_options={"api_version": "v1beta"})
    interaction = client.interactions.create(
        model="gemini-4-hydrogen",
        input=[
            {"type": "text", "text": "List the section headings."},
            {
                "type": "document",
                "data": pathlib.Path("report.pdf"),
                "mime_type": "application/pdf",
                # Send the extracted page text, without page images.
                "processing": {
                    "type": "static",
                    "page_options": {"content_layers": ["page_text"]},
                },
            },
        ],
    )
    print(interaction.output_text)
    # [END paths['/{api_version}/interactions'].post:document_text_only]
    self.assertEqual(interaction.status, "completed")
    self.assertNotEmpty(interaction.output_text)

  def test_api_version_interactions_post_document_resolution(self):
    # [START paths['/{api_version}/interactions'].post:document_resolution]
    import pathlib
    from google import genai

    # [setup]
    import urllib.request

    urllib.request.urlretrieve(
        "https://www.berkshirehathaway.com/letters/2023ltr.pdf", "report.pdf"
    )
    # [/setup]

    client = genai.Client(http_options={"api_version": "v1beta"})
    interaction = client.interactions.create(
        model="gemini-4-hydrogen",
        input=[
            {"type": "text", "text": "Which pages contain tables?"},
            {
                "type": "document",
                "data": pathlib.Path("report.pdf"),
                "mime_type": "application/pdf",
                # Skim the page images at low resolution.
                "resolution": "low",
                "processing": {
                    "type": "static",
                    "page_options": {"content_layers": ["page_image"]},
                },
            },
        ],
    )
    print(interaction.output_text)
    # [END paths['/{api_version}/interactions'].post:document_resolution]
    self.assertEqual(interaction.status, "completed")
    self.assertNotEmpty(interaction.output_text)

  def test_api_version_interactions_post_document_office(self):
    # [START paths['/{api_version}/interactions'].post:document_office]
    import pathlib
    from google import genai

    # [setup]
    import urllib.request

    urllib.request.urlretrieve(
        "https://calibre-ebook.com/downloads/demos/demo.docx", "demo.docx"
    )
    # [/setup]

    client = genai.Client(http_options={"api_version": "v1beta"})
    interaction = client.interactions.create(
        model="gemini-4-hydrogen",
        input=[
            {"type": "text", "text": "Summarize the first page."},
            {
                "type": "document",
                "data": pathlib.Path("demo.docx"),
                "mime_type": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
                "processing": {
                    "type": "static",
                    "page_options": {"start_page": 1, "end_page": 1},
                },
            },
        ],
    )
    print(interaction.output_text)
    # [END paths['/{api_version}/interactions'].post:document_office]
    self.assertEqual(interaction.status, "completed")
    self.assertNotEmpty(interaction.output_text)

  def test_api_version_interactions_post_document_spreadsheet(self):
    # [START paths['/{api_version}/interactions'].post:document_spreadsheet]
    import pathlib
    from google import genai

    # [setup]
    import urllib.request

    urllib.request.urlretrieve(
        "https://go.microsoft.com/fwlink/?LinkID=521962", "financials.xlsx"
    )
    # [/setup]

    client = genai.Client(http_options={"api_version": "v1beta"})
    interaction = client.interactions.create(
        model="gemini-4-hydrogen",
        input=[
            {"type": "text", "text": "Which country has the highest sales?"},
            {
                "type": "document",
                "data": pathlib.Path("financials.xlsx"),
                "mime_type": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
                "processing": {
                    "type": "static",
                    "spreadsheet_options": {
                        "sheet_index": 1,
                        "visible_cells": "A1:P50",
                        "content_layers": ["data", "formulas"],
                    },
                },
            },
        ],
    )
    print(interaction.output_text)
    # [END paths['/{api_version}/interactions'].post:document_spreadsheet]
    self.assertEqual(interaction.status, "completed")
    self.assertNotEmpty(interaction.output_text)


class InteractionsFeatureSamplesTest(parameterized.TestCase):
  """Samples for long decode, tool search, thinking, and agent model selection."""

  def test_api_version_interactions_post_long_decode_background(self):
    # [START paths['/{api_version}/interactions'].post:long_decode_background]
    import time
    from google import genai

    client = genai.Client()
    interaction = client.interactions.create(
        model="gemini-4-hydrogen",
        input="Write a detailed proof that there are infinitely many prime numbers.",
        background=True,
        generation_config={
            "max_output_tokens": 262144,
            "thinking_level": "high",
        },
    )

    while interaction.status in ("in_progress", "queued"):
      time.sleep(5)
      interaction = client.interactions.get(id=interaction.id)

    chunks = []
    for step in interaction.steps or []:
      if step.type == "model_output":
        for content in step.content or []:
          if content.type == "text":
            chunks.append(content.text)
    text = "".join(chunks)
    print(text)
    # [END paths['/{api_version}/interactions'].post:long_decode_background]
    self.assertEqual(interaction.status, "completed")
    self.assertNotEmpty(text)

  def test_api_version_interactions_post_automatic_continuation(self):
    # [START paths['/{api_version}/interactions'].post:automatic_continuation]
    from google import genai

    client = genai.Client()
    interaction = client.interactions.create(
        model="gemini-4-hydrogen",
        input="Write a detailed proof that there are infinitely many prime numbers.",
        automatic_continuation=True,
        generation_config={
            "max_output_tokens": 262144,
            "thinking_level": "high",
        },
    )
    print(interaction.output_text)
    # [END paths['/{api_version}/interactions'].post:automatic_continuation]
    self.assertEqual(interaction.status, "completed")
    self.assertNotEmpty(interaction.output_text)
    self.assertEqual(interaction.continuation_ids[-1], interaction.id)

  def test_api_version_interactions_post_automatic_continuation_streaming(self):
    from google import genai

    client = genai.Client()
    stream = client.interactions.create(
        model="gemini-4-hydrogen",
        input="Write a 500 word story about a robot.",
        stream=True,
        automatic_continuation=True,
    )
    chunks = []
    final_status = None
    for event in stream:
      if event.event_type == "step.delta" and event.delta.type == "text":
        print(event.delta.text, end="", flush=True)
        chunks.append(event.delta.text)
      elif (
          event.event_type == "interaction.completed"
          and event.interaction.status != "requires_continuation"
      ):
        final_status = event.interaction.status
    self.assertEqual(final_status, "completed")
    self.assertNotEmpty("".join(chunks))

  def test_api_version_interactions_post_automatic_continuation_async(self):
    import asyncio
    from google import genai

    async def main():
      client = genai.Client()
      interaction = await client.aio.interactions.create(
          model="gemini-4-hydrogen",
          input="Write a 500 word story about a robot.",
          automatic_continuation=True,
      )
      print(interaction.output_text)
      return interaction

    interaction = asyncio.run(main())
    self.assertEqual(interaction.status, "completed")
    self.assertNotEmpty(interaction.output_text)

  def test_api_version_interactions_post_automatic_continuation_streaming_async(
      self,
  ):
    import asyncio
    from google import genai

    async def main():
      client = genai.Client()
      stream = await client.aio.interactions.create(
          model="gemini-4-hydrogen",
          input="Write a 500 word story about a robot.",
          stream=True,
          automatic_continuation=True,
      )
      chunks = []
      final_status = None
      async for event in stream:
        if event.event_type == "step.delta" and event.delta.type == "text":
          print(event.delta.text, end="", flush=True)
          chunks.append(event.delta.text)
        elif (
            event.event_type == "interaction.completed"
            and event.interaction.status != "requires_continuation"
        ):
          final_status = event.interaction.status
      return chunks, final_status

    chunks, final_status = asyncio.run(main())
    self.assertEqual(final_status, "completed")
    self.assertNotEmpty("".join(chunks))

  def test_api_version_interactions_post_continuation(self):
    # [START paths['/{api_version}/interactions'].post:continuation]
    from google import genai

    client = genai.Client()
    interaction = client.interactions.create(
        model="gemini-4-hydrogen",
        input="Write a detailed proof that there are infinitely many prime numbers.",
        automatic_continuation=False,
        generation_config={
            "max_output_tokens": 262144,
            "thinking_level": "high",
        },
    )
    text = interaction.output_text or ""

    while (
        interaction.status == "requires_continuation"
        and interaction.continuation_token
    ):
      interaction = client.interactions.create(
          model="gemini-4-hydrogen",
          previous_interaction_id=interaction.id,
          continuation_token=interaction.continuation_token,
          automatic_continuation=False,
          generation_config={
              "max_output_tokens": 262144,
              "thinking_level": "high",
          },
      )
      text += interaction.output_text or ""
    print(text)
    # [END paths['/{api_version}/interactions'].post:continuation]
    self.assertEqual(interaction.status, "completed")
    self.assertNotEmpty(text)

  def test_api_version_interactions_post_continuation_streaming(self):
    from google import genai

    client = genai.Client()
    stream = client.interactions.create(
        model="gemini-4-hydrogen",
        input="Write a 500 word story about a robot.",
        stream=True,
        automatic_continuation=False,
    )

    while True:
      status = None
      interaction_id = None
      continuation_token = None
      for event in stream:
        if event.event_type == "step.delta" and event.delta.type == "text":
          print(event.delta.text, end="", flush=True)
        elif event.event_type == "interaction.completed":
          status = event.interaction.status
          interaction_id = event.interaction.id
          continuation_token = event.interaction.continuation_token

      if status != "requires_continuation" or not continuation_token:
        break

      stream = client.interactions.create(
          model="gemini-4-hydrogen",
          previous_interaction_id=interaction_id,
          continuation_token=continuation_token,
          stream=True,
          automatic_continuation=False,
      )
    self.assertEqual(status, "completed")

  def test_schema_ToolSearch_tool_search(self):
    # [START components.schemas.ToolSearch:tool_search]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})
    interaction = client.interactions.create(
        model="gemini-4-hydrogen",
        input="Convert 100 USD to EUR.",
        tools=[
            {"type": "tool_search"},
            {
                "type": "function",
                "name": "convert_currency",
                "description": "Convert an amount from one currency to another.",
                "defer_loading": True,
                "parameters": {
                    "type": "object",
                    "properties": {
                        "amount": {"type": "number"},
                        "to": {"type": "string"},
                    },
                    "required": ["amount", "to"],
                },
            },
        ],
    )
    for step in interaction.steps or []:
      print(step.type, getattr(step, "name", ""))
    # [END components.schemas.ToolSearch:tool_search]
    self.assertNotEmpty(interaction.steps)

  def test_api_version_interactions_post_tool_search(self):
    # [START paths['/{api_version}/interactions'].post:tool_search]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})
    interaction = client.interactions.create(
        model="gemini-4-hydrogen",
        input="Check the temperature in London and convert 100 USD to EUR.",
        tools=[
            {"type": "tool_search"},
            {
                "type": "function",
                "name": "convert_currency",
                "description": "Convert an amount from one currency to another.",
                "defer_loading": True,
                "parameters": {
                    "type": "object",
                    "properties": {
                        "amount": {"type": "number"},
                        "to": {"type": "string"},
                    },
                    "required": ["amount", "to"],
                },
            },
            {
                "type": "mcp_server",
                "name": "weather_service",
                "url": "https://gemini-api-demos.uc.r.appspot.com/mcp",
                "defer_loading": True,
            },
        ],
    )
    for step in interaction.steps or []:
      print(step.type, getattr(step, "name", ""))
    # [END paths['/{api_version}/interactions'].post:tool_search]
    self.assertNotEmpty(interaction.steps)

  def test_api_version_interactions_post_thinking(self):
    # [START paths['/{api_version}/interactions'].post:thinking]
    from google import genai

    client = genai.Client()
    interaction = client.interactions.create(
        model="gemini-4-neon",
        input=(
            "Audit a distributed payment retry queue for race conditions and"
            " summarize the lock acquisition invariants."
        ),
        generation_config={
            "thinking_level": "xhigh",
            "thinking_summaries": "auto",
        },
    )
    for step in interaction.steps or []:
      if step.type == "thought":
        for block in step.summary or []:
          if block.type == "text":
            print(block.text)
    print(interaction.output_text)
    # [END paths['/{api_version}/interactions'].post:thinking]
    self.assertEqual(interaction.status, "completed")
    self.assertNotEmpty(interaction.output_text)

  def test_api_version_interactions_post_antigravity_model(self):
    # [START paths['/{api_version}/interactions'].post:antigravity_model]
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})
    interaction = client.interactions.create(
        agent="antigravity-preview-09-2026",
        input=(
            "Summarize the key differences between functional and"
            " object-oriented programming."
        ),
        environment="remote",
        agent_config={
            "type": "antigravity",
            "model": "gemini-4-carbon",
        },
    )
    print(interaction.output_text)
    # [END paths['/{api_version}/interactions'].post:antigravity_model]
    self.assertEqual(interaction.status, "completed")
    self.assertNotEmpty(interaction.output_text)


class MediaGenerationSamplesTest(parameterized.TestCase):
  """Samples for native image, speech, and video generation."""

  def setUp(self):
    super().setUp()
    # The samples write output files relative to the working directory.
    self.enter_context(contextlib.chdir(self.create_tempdir().full_path))

  def test_api_version_interactions_post_image_generation(self):
    # [START paths['/{api_version}/interactions'].post:image_generation]
    import base64
    from google import genai

    client = genai.Client()
    interaction = client.interactions.create(
        model="gemini-nano-banana-3",
        input=(
            "Create a picture of a nano banana dish in a fancy restaurant with"
            " a Gemini theme."
        ),
    )
    if interaction.output_image and interaction.output_image.data:
      with open("generated_image.png", "wb") as f:
        f.write(base64.b64decode(interaction.output_image.data))
    # [END paths['/{api_version}/interactions'].post:image_generation]
    self.assertEqual(interaction.status, "completed")
    self.assertIsNotNone(interaction.output_image)

  def test_api_version_interactions_post_speech_generation(self):
    # [START paths['/{api_version}/interactions'].post:speech_generation]
    import base64
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})
    interaction = client.interactions.create(
        model="gemini-3.8-flash-tts",
        input=[{
            "type": "user_input",
            "content": [{
                "type": "text",
                "text": "Have a wonderful day!",
                "annotations": [{
                    "type": "speech_metadata",
                    "style": "cheerful and friendly",
                }],
            }],
        }],
        response_format={"type": "audio"},
        generation_config={
            "speech_config": [{"voice": "Kore"}],
        },
    )
    if interaction.output_audio and interaction.output_audio.data:
      with open("out.wav", "wb") as f:
        f.write(base64.b64decode(interaction.output_audio.data))
    # [END paths['/{api_version}/interactions'].post:speech_generation]
    self.assertEqual(interaction.status, "completed")
    self.assertIsNotNone(interaction.output_audio)

  def test_api_version_interactions_post_video_generation(self):
    # [START paths['/{api_version}/interactions'].post:video_generation]
    import base64
    from google import genai

    client = genai.Client(http_options={"api_version": "v1beta"})
    interaction = client.interactions.create(
        model="gemini-omni-1.2-flash",
        input=(
            "A marble rolling fast on a chain reaction style track, continuous"
            " smooth shot."
        ),
    )
    if interaction.output_video and interaction.output_video.data:
      with open("marble.mp4", "wb") as f:
        f.write(base64.b64decode(interaction.output_video.data))
    # [END paths['/{api_version}/interactions'].post:video_generation]
    self.assertEqual(interaction.status, "completed")
    self.assertIsNotNone(interaction.output_video)


if __name__ == "__main__":
  absltest.main()
