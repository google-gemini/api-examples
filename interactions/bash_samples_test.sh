#!/bin/bash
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

set -e

sample_upload_api_version_environments_environment_files_path_put_start_upload() {
# [START paths['/upload/{api_version}/environments/{environment}/files/{path}'].put:start_upload]
curl -i -X PUT \
  'https://generativelanguage.googleapis.com/upload/v1beta/environments/env_abc123/files/main.py?overwrite=true' \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H 'X-Goog-Upload-Protocol: resumable' \
  -H 'X-Goog-Upload-Command: start' \
  -H "X-Goog-Upload-Header-Content-Length: $(wc -c < main.py)" \
  -H 'X-Goog-Upload-Header-Content-Type: text/x-python'
# [END paths['/upload/{api_version}/environments/{environment}/files/{path}'].put:start_upload]
}

sample_api_version_agents_get_list() {
# [START paths['/{api_version}/agents'].get:list]
curl -X GET https://generativelanguage.googleapis.com/v1beta/agents \
  -H "x-goog-api-key: $GEMINI_API_KEY"
# [END paths['/{api_version}/agents'].get:list]
}

sample_api_version_agents_post_create() {
# [START paths['/{api_version}/agents'].post:create]
curl -X POST https://generativelanguage.googleapis.com/v1beta/agents \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "id": "research-assistant-abc123",
    "base_agent": "antigravity-preview-09-2026",
    "description": "A helpful research assistant.",
    "system_instruction": "You are a helpful research assistant.",
    "base_environment": "remote",
    "tools": [{"type": "google_search"}]
  }'
# [END paths['/{api_version}/agents'].post:create]
}

sample_api_version_agents_post_with_sources() {
# [START paths['/{api_version}/agents'].post:with_sources]
curl -X POST https://generativelanguage.googleapis.com/v1beta/agents \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "id": "data-analyst-abc123",
    "base_agent": "antigravity-preview-09-2026",
    "system_instruction": "You are a data analyst. Always include visualizations and export results as PDF.",
    "base_environment": {
      "type": "remote",
      "sources": [
        {
          "type": "inline",
          "target": ".agents/AGENTS.md",
          "content": "Always use matplotlib for charts. Include a summary table in every report."
        },
        {
          "type": "repository",
          "source": "https://github.com/my-org/analysis-templates",
          "target": "/workspace/templates"
        }
      ]
    }
  }'
# [END paths['/{api_version}/agents'].post:with_sources]
}

sample_api_version_agents_post_fork_from_env() {
# [START paths['/{api_version}/agents'].post:fork_from_env]
# Step 1: Set up the environment interactively
RESPONSE=$(curl -s -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "agent": "antigravity-preview-09-2026",
    "input": "Write a basic Hello World template to /workspace/template.py.",
    "environment": "remote"
  }')
ENV_ID=$(echo "$RESPONSE" | python3 -c "import sys,json; print(json.load(sys.stdin)['environment_id'])")

# Step 2: Fork that environment into a named agent
curl -X POST https://generativelanguage.googleapis.com/v1beta/agents \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d "{
    \"id\": \"my-data-analyst\",
    \"base_agent\": \"antigravity-preview-09-2026\",
    \"system_instruction\": \"You are a data analyst. Use the template at /workspace/template.py for all reports.\",
    \"base_environment\": \"$ENV_ID\"
  }"
# [END paths['/{api_version}/agents'].post:fork_from_env]
}

sample_api_version_agents_id_delete_delete() {
# [START paths['/{api_version}/agents/{id}'].delete:delete]
curl -X DELETE https://generativelanguage.googleapis.com/v1beta/agents/ag_abc123 \
  -H "x-goog-api-key: $GEMINI_API_KEY"
# [END paths['/{api_version}/agents/{id}'].delete:delete]
}

sample_api_version_agents_id_get_get() {
# [START paths['/{api_version}/agents/{id}'].get:get]
curl -X GET https://generativelanguage.googleapis.com/v1beta/agents/ag_abc123 \
  -H "x-goog-api-key: $GEMINI_API_KEY"
# [END paths['/{api_version}/agents/{id}'].get:get]
}

sample_api_version_environments_get_list() {
# [START paths['/{api_version}/environments'].get:list]
curl -X GET https://generativelanguage.googleapis.com/v1beta/environments \
  -H "x-goog-api-key: $GEMINI_API_KEY"
# [END paths['/{api_version}/environments'].get:list]
}

sample_api_version_environments_post_create() {
# [START paths['/{api_version}/environments'].post:create]
curl -X POST https://generativelanguage.googleapis.com/v1beta/environments \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "sources": [{
      "type": "inline",
      "target": "main.py",
      "content": "print(\"Hello, World!\")"
    }]
  }'
# [END paths['/{api_version}/environments'].post:create]
}

sample_api_version_environments_post_copy() {
# [START paths['/{api_version}/environments'].post:copy]
curl -X POST https://generativelanguage.googleapis.com/v1beta/environments \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "from_environment": "environments/env_abc123"
  }'
# [END paths['/{api_version}/environments'].post:copy]
}

sample_api_version_environments_environment_files_path_get_list_files() {
# [START paths['/{api_version}/environments/{environment}/files/{path}'].get:list_files]
curl -X GET 'https://generativelanguage.googleapis.com/v1beta/environments/env_abc123/files/src' \
  -H "x-goog-api-key: $GEMINI_API_KEY"
# [END paths['/{api_version}/environments/{environment}/files/{path}'].get:list_files]
}

sample_api_version_environments_environment_files_path_get_get_file() {
# [START paths['/{api_version}/environments/{environment}/files/{path}'].get:get_file]
curl -X GET 'https://generativelanguage.googleapis.com/v1beta/environments/env_abc123/files/main.py' \
  -H "x-goog-api-key: $GEMINI_API_KEY"
# [END paths['/{api_version}/environments/{environment}/files/{path}'].get:get_file]
}

sample_api_version_environments_environment_files_path_get_download_file() {
# [START paths['/{api_version}/environments/{environment}/files/{path}'].get:download_file]
curl -X GET 'https://generativelanguage.googleapis.com/v1beta/environments/env_abc123/files/src/main.py?alt=media' \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  --output main.py
# [END paths['/{api_version}/environments/{environment}/files/{path}'].get:download_file]
}

sample_api_version_environments_id_delete_delete() {
# [START paths['/{api_version}/environments/{id}'].delete:delete]
curl -X DELETE https://generativelanguage.googleapis.com/v1beta/environments/env_abc123 \
  -H "x-goog-api-key: $GEMINI_API_KEY"
# [END paths['/{api_version}/environments/{id}'].delete:delete]
}

sample_api_version_environments_id_get_get() {
# [START paths['/{api_version}/environments/{id}'].get:get]
curl -X GET https://generativelanguage.googleapis.com/v1beta/environments/env_abc123 \
  -H "x-goog-api-key: $GEMINI_API_KEY"
# [END paths['/{api_version}/environments/{id}'].get:get]
}

sample_api_version_interactions_post_simple() {
# [START paths['/{api_version}/interactions'].post:simple]
curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-4-hydrogen",
    "input": "Hello, how are you?"
  }'
# [END paths['/{api_version}/interactions'].post:simple]
}

sample_api_version_interactions_post_multi_turn() {
# [START paths['/{api_version}/interactions'].post:multi_turn]
curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-4-hydrogen",
    "input": [
      { "type": "user_input", "content": [{ "type": "text", "text": "Hello!" }] },
      { "type": "model_output", "content": [{ "type": "text", "text": "Hi there! How can I help you today?" }] },
      { "type": "user_input", "content": [{ "type": "text", "text": "What is the capital of France?" }] }
    ]
  }'
# [END paths['/{api_version}/interactions'].post:multi_turn]
}

sample_api_version_interactions_post_multimodal_image() {
# [START paths['/{api_version}/interactions'].post:multimodal_image]
curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-4-hydrogen",
    "input": [
      {
        "type": "text",
        "text": "What is in this picture?"
      },
      {
        "type": "image",
        "data": "BASE64_ENCODED_IMAGE",
        "mime_type": "image/png"
      }
    ]
  }'
# [END paths['/{api_version}/interactions'].post:multimodal_image]
}

sample_api_version_interactions_post_function_calling() {
# [START paths['/{api_version}/interactions'].post:function_calling]
curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-4-hydrogen",
    "tools": [
      {
        "type": "function",
        "name": "get_weather",
        "description": "Get the current weather in a given location",
        "parameters": {
          "type": "object",
          "properties": {
            "location": {
              "type": "string",
              "description": "The city and state, e.g. San Francisco, CA"
            }
          },
          "required": [
            "location"
          ]
        }
      }
    ],
    "input": "What is the weather like in Boston, MA?"
  }'
# [END paths['/{api_version}/interactions'].post:function_calling]
}

sample_api_version_interactions_post_deep_research() {
# [START paths['/{api_version}/interactions'].post:deep_research]
curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "agent": "deep-research-preview-04-2026",
    "input": "Find a cure to cancer",
    "background": true
  }'
# [END paths['/{api_version}/interactions'].post:deep_research]
}

sample_api_version_interactions_post_antigravity() {
# [START paths['/{api_version}/interactions'].post:antigravity]
curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "agent": "antigravity-preview-09-2026",
    "input": "Read Hacker News, summarize the top 5 stories, and save results as a markdown file.",
    "environment": "remote"
  }'
# [END paths['/{api_version}/interactions'].post:antigravity]
}

sample_api_version_interactions_post_reuse_env() {
# [START paths['/{api_version}/interactions'].post:reuse_env]
# Step 1: Create an interaction with a fresh remote environment.
RESPONSE=$(curl -s -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -H "Api-Revision: 2026-05-20" \
  -d '{
    "agent": "antigravity-preview-09-2026",
    "input": "Write a hello world script at /workspace/hello.py.",
    "environment": "remote"
  }')
INTERACTION_ID=$(echo "$RESPONSE" | python3 -c "import sys,json; print(json.load(sys.stdin)['id'])")
ENV_ID=$(echo "$RESPONSE" | python3 -c "import sys,json; print(json.load(sys.stdin)['environment_id'])")

# Step 2: Reuse the same environment in a follow-up interaction.
curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d "{
    \"agent\": \"antigravity-preview-09-2026\",
    \"input\": \"Modify the script to accept a name argument and greet the user.\",
    \"environment\": \"$ENV_ID\",
    \"previous_interaction_id\": \"$INTERACTION_ID\"
  }"
# [END paths['/{api_version}/interactions'].post:reuse_env]
}

sample_api_version_interactions_post_with_sources() {
# [START paths['/{api_version}/interactions'].post:with_sources]
curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "agent": "antigravity-preview-09-2026",
    "input": "List all files under /workspace and summarize what you find.",
    "environment": {
      "type": "remote",
      "sources": [
        {
          "type": "repository",
          "source": "https://github.com/octocat/Spoon-Knife",
          "target": "/workspace/repo"
        },
        {
          "type": "inline",
          "content": "Focus on Python files only.",
          "target": "/workspace/notes.txt"
        }
      ]
    }
  }'
# [END paths['/{api_version}/interactions'].post:with_sources]
}

sample_api_version_interactions_post_custom_agent() {
# [START paths['/{api_version}/interactions'].post:custom_agent]
# Step 1: Create a custom agent.
curl -X POST https://generativelanguage.googleapis.com/v1beta/agents \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "id": "code-reviewer",
    "base_agent": "antigravity-preview-09-2026",
    "system_instruction": "You are a senior code reviewer. Check every file for bugs, style issues, and security vulnerabilities.",
    "base_environment": {
      "type": "remote",
      "sources": [{
        "type": "repository",
        "source": "https://github.com/octocat/Spoon-Knife",
        "target": "/workspace/repo"
      }]
    }
  }'

# Step 2: Use the custom agent.
curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "agent": "code-reviewer",
    "input": "Review the latest changes in /workspace/repo/src and file a summary.",
    "environment": "remote"
  }'
# [END paths['/{api_version}/interactions'].post:custom_agent]
}

sample_api_version_interactions_id_delete_delete() {
# [START paths['/{api_version}/interactions/{id}'].delete:delete]
# [setup]
INTERACTION_ID=$(curl -s -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \ -d '{"model": "gemini-4-hydrogen", "input": "Hello"}' \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['id'])")
# [/setup]

curl -X DELETE "https://generativelanguage.googleapis.com/v1beta/interactions/$INTERACTION_ID" \
  -H "x-goog-api-key: $GEMINI_API_KEY"
# [END paths['/{api_version}/interactions/{id}'].delete:delete]
}

sample_api_version_interactions_id_get_get() {
# [START paths['/{api_version}/interactions/{id}'].get:get]
# [setup]
INTERACTION_ID=$(curl -s -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -H "Api-Revision: 2026-05-20" \
  -d '{"model": "gemini-4-hydrogen", "input": "Say hello."}' \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['id'])")
# [/setup]

curl -X GET "https://generativelanguage.googleapis.com/v1beta/interactions/$INTERACTION_ID" \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Api-Revision: 2026-05-20"
# [END paths['/{api_version}/interactions/{id}'].get:get]
}

sample_api_version_interactions_id_cancel_post_cancel() {
# [START paths['/{api_version}/interactions/{id}/cancel'].post:cancel]
# [setup]
INTERACTION_ID=$(curl -s -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \ -d '{"model": "gemini-4-hydrogen", "input": "Write a long essay about the history of computing.", "background": true}' \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['id'])")
# [/setup]

curl -X POST "https://generativelanguage.googleapis.com/v1beta/interactions/$INTERACTION_ID/cancel" \
  -H "x-goog-api-key: $GEMINI_API_KEY"
# [END paths['/{api_version}/interactions/{id}/cancel'].post:cancel]
}

sample_schema_CodeExecution_code_execution() {
# [START components.schemas.CodeExecution:code_execution]
curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-4-hydrogen",
    "tools": [{
      "type": "code_execution"
    }],
    "input": "Calculate the first 10 Fibonacci numbers"
  }'
# [END components.schemas.CodeExecution:code_execution]
}

sample_schema_ComputerUse_computer_use() {
# [START components.schemas.ComputerUse:computer_use]
curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-4-hydrogen",
    "tools": [{
      "type": "computer_use"
    }],
    "input": "Find a flight to Tokyo"
  }'
# [END components.schemas.ComputerUse:computer_use]
}

sample_schema_FileSearch_file_search() {
# [START components.schemas.FileSearch:file_search]
curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-4-hydrogen",
    "tools": [{
      "type": "file_search",
      "file_search_store_names": ["fileSearchStores/m64d1sevsr4y-xfyawui3fxqg"]
    }],
    "input": "Who is the author of the book?"
  }'
# [END components.schemas.FileSearch:file_search]
}

sample_schema_Function_function_calling() {
# [START components.schemas.Function:function_calling]
curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-4-hydrogen",
    "tools": [{
      "type": "function",
      "name": "get_weather",
      "description": "Get the current weather in a given location",
      "parameters": {
        "type": "object",
        "properties": {
          "location": {
            "type": "string",
            "description": "The city and state, e.g. San Francisco, CA"
          }
        },
        "required": ["location"]
      }
    }],
    "input": "What is the weather like in Boston, MA?"
  }'
# [END components.schemas.Function:function_calling]
}

sample_schema_GoogleMaps_google_maps() {
# [START components.schemas.GoogleMaps:google_maps]
curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-4-hydrogen",
    "tools": [{
      "type": "google_maps",
      "latitude": 37.7749,
      "longitude": -122.4194
    }],
    "input": "What is the best food near me?"
  }'
# [END components.schemas.GoogleMaps:google_maps]
}

sample_schema_GoogleSearch_google_search() {
# [START components.schemas.GoogleSearch:google_search]
curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-4-hydrogen",
    "tools": [{
      "type": "google_search"
    }],
    "input": "Who is the current president of France?"
  }'
# [END components.schemas.GoogleSearch:google_search]
}

sample_schema_McpServer_mcp_server() {
# [START components.schemas.McpServer:mcp_server]
curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-4-hydrogen",
    "tools": [{
      "type": "mcp_server",
      "name": "weather_service",
      "url": "https://gemini-api-demos.uc.r.appspot.com/mcp"
    }],
    "input": "Today is 12-05-2025, what is the temperature today in London?"
  }'
# [END components.schemas.McpServer:mcp_server]
}

sample_schema_UrlContext_url_context() {
# [START components.schemas.UrlContext:url_context]
curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-4-hydrogen",
    "tools": [{
      "type": "url_context"
    }],
    "input": "Summarize https://www.example.com"
  }'
# [END components.schemas.UrlContext:url_context]
}

sample_api_version_voices_get_list() {
# [START paths['/{api_version}/voices'].get:list]
curl -X GET https://generativelanguage.googleapis.com/v1beta/voices \
  -H "x-goog-api-key: $GEMINI_API_KEY"
# [END paths['/{api_version}/voices'].get:list]
}

sample_api_version_voices_post_create() {
# [START paths['/{api_version}/voices'].post:create]
curl -X POST https://generativelanguage.googleapis.com/v1beta/voices \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "store": true,
    "voice": {
      "type": "prompted",
      "display_name": "Warm Narrator",
      "language_code": "en-US",
      "prompted": {
        "input": "A warm, friendly narrator voice with a calm pace."
      }
    }
  }'
# [END paths['/{api_version}/voices'].post:create]
}

sample_api_version_voices_voicesid_get_get() {
# [START paths['/{api_version}/voices/{voicesId}'].get:get]
curl -X GET https://generativelanguage.googleapis.com/v1beta/voices/voice_abc123 \
  -H "x-goog-api-key: $GEMINI_API_KEY"
# [END paths['/{api_version}/voices/{voicesId}'].get:get]
}

sample_api_version_voices_voicesid_delete_delete() {
# [START paths['/{api_version}/voices/{voicesId}'].delete:delete]
curl -X DELETE https://generativelanguage.googleapis.com/v1beta/voices/voice_abc123 \
  -H "x-goog-api-key: $GEMINI_API_KEY"
# [END paths['/{api_version}/voices/{voicesId}'].delete:delete]
}

sample_api_version_triggers_post_create() {
# [START paths['/{api_version}/triggers'].post:create]
curl -X POST https://generativelanguage.googleapis.com/v1beta/triggers \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "schedule": "0 9 * * *",
    "time_zone": "America/New_York",
    "interaction": {
      "agent": "antigravity-preview-09-2026",
      "input": "Summarize top news stories.",
      "environment": "remote"
    }
  }'
# [END paths['/{api_version}/triggers'].post:create]
}

sample_api_version_decisions_post_noul() {
# [START paths['/{api_version}/decisions'].post:noul]
curl -X POST https://generativelanguage.googleapis.com/v1beta/decisions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-decision-2",
    "input": "Customer message: Hi, I was charged twice for my monthly subscription this morning. Can you refund the duplicate charge?",
    "questions": {
      "needs_billing_refund": {
        "type": "noul",
        "instructions": "Determine whether the customer is requesting a billing refund.",
        "criteria": {
          "true_description": "The customer explicitly asks for a refund or reversal of a charge.",
          "false_description": "The customer is asking a general question or reporting a non-billing issue."
        }
      }
    }
  }'
# [END paths['/{api_version}/decisions'].post:noul]
}

sample_api_version_decisions_post_choice() {
# [START paths['/{api_version}/decisions'].post:choice]
curl -X POST https://generativelanguage.googleapis.com/v1beta/decisions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-decision-2",
    "input": "Customer message: Every time I click Export to PDF, the app freezes and crashes with error code 504.",
    "questions": {
      "ticket_route": {
        "type": "choice",
        "instructions": "Route the support ticket to the most appropriate team.",
        "criteria": {
          "billing": "Invoices, charges, refunds, or subscription plan changes.",
          "technical_support": "Bugs, crashes, errors, or product functionality issues.",
          "account_access": "Login, password reset, or two-factor authentication issues."
        }
      }
    }
  }'
# [END paths['/{api_version}/decisions'].post:choice]
}

sample_api_version_decisions_post_score() {
# [START paths['/{api_version}/decisions'].post:score]
curl -X POST https://generativelanguage.googleapis.com/v1beta/decisions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-decision-2",
    "input": "Draft reply: Duplicate charge refunded ($19.99) to your Visa ending in 4242. It will appear on your statement within 3-5 business days.",
    "questions": {
      "clarity": {
        "type": "score",
        "instructions": "Score the clarity and actionability of the customer support reply.",
        "criteria": [
          "Unclear, confusing, or missing key details.",
          "Partially clear, but leaves important questions unanswered.",
          "Clear, concise, and gives concrete details and timeline."
        ]
      }
    }
  }'
# [END paths['/{api_version}/decisions'].post:score]
}

sample_api_version_decisions_post_batch() {
# [START paths['/{api_version}/decisions'].post:batch]
curl -X POST https://generativelanguage.googleapis.com/v1beta/decisions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-decision-2",
    "input": "Customer message: Production API requests have been failing with 503 errors for the past 20 minutes, blocking all checkout traffic!",
    "questions": {
      "is_outage": {
        "type": "noul",
        "instructions": "Determine whether the customer is reporting an active production outage."
      },
      "priority": {
        "type": "choice",
        "instructions": "Select the incident priority level.",
        "criteria": {
          "p1_critical": "Production outage blocking core business traffic.",
          "p2_high": "Major feature degraded with a workaround available.",
          "p3_normal": "Minor bug or general question."
        }
      },
      "urgency": {
        "type": "score",
        "instructions": "Rate the urgency of immediate escalation.",
        "criteria": [
          "Routine inquiry, standard SLA.",
          "Time-sensitive issue needing same-day follow-up.",
          "Immediate escalation required for active production impact."
        ]
      }
    }
  }'
# [END paths['/{api_version}/decisions'].post:batch]
}

sample_api_version_interactions_post_document() {
# [START paths['/{api_version}/interactions'].post:document]
# [setup]
curl -fsSL -o report.pdf https://www.berkshirehathaway.com/letters/2023ltr.pdf
# [/setup]
# Write the request to a file: inline base64 data can exceed the shell's
# argument size limit.
cat > request.json <<EOF
{
  "model": "gemini-4-hydrogen",
  "input": [
    {"type": "text", "text": "Summarize this document."},
    {
      "type": "document",
      "mime_type": "application/pdf",
      "data": "$(base64 -w0 report.pdf)"
    }
  ]
}
EOF

curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d @request.json
# [END paths['/{api_version}/interactions'].post:document]
}

sample_api_version_interactions_post_document_page_range() {
# [START paths['/{api_version}/interactions'].post:document_page_range]
# [setup]
curl -fsSL -o report.pdf https://www.berkshirehathaway.com/letters/2023ltr.pdf
# [/setup]
# Only send pages 2 through 3 (1-indexed, inclusive).
cat > request.json <<EOF
{
  "model": "gemini-4-hydrogen",
  "input": [
    {"type": "text", "text": "Summarize these pages."},
    {
      "type": "document",
      "mime_type": "application/pdf",
      "data": "$(base64 -w0 report.pdf)",
      "processing": {
        "type": "static",
        "page_options": {"start_page": 2, "end_page": 3}
      }
    }
  ]
}
EOF

curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d @request.json
# [END paths['/{api_version}/interactions'].post:document_page_range]
}

sample_api_version_interactions_post_document_text_only() {
# [START paths['/{api_version}/interactions'].post:document_text_only]
# [setup]
curl -fsSL -o report.pdf https://www.berkshirehathaway.com/letters/2023ltr.pdf
# [/setup]
# Send the extracted page text, without page images.
cat > request.json <<EOF
{
  "model": "gemini-4-hydrogen",
  "input": [
    {"type": "text", "text": "List the section headings."},
    {
      "type": "document",
      "mime_type": "application/pdf",
      "data": "$(base64 -w0 report.pdf)",
      "processing": {
        "type": "static",
        "page_options": {"content_layers": ["page_text"]}
      }
    }
  ]
}
EOF

curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d @request.json
# [END paths['/{api_version}/interactions'].post:document_text_only]
}

sample_api_version_interactions_post_document_resolution() {
# [START paths['/{api_version}/interactions'].post:document_resolution]
# [setup]
curl -fsSL -o report.pdf https://www.berkshirehathaway.com/letters/2023ltr.pdf
# [/setup]
# Skim the page images at low resolution.
cat > request.json <<EOF
{
  "model": "gemini-4-hydrogen",
  "input": [
    {"type": "text", "text": "Which pages contain tables?"},
    {
      "type": "document",
      "mime_type": "application/pdf",
      "data": "$(base64 -w0 report.pdf)",
      "resolution": "low",
      "processing": {
        "type": "static",
        "page_options": {"content_layers": ["page_image"]}
      }
    }
  ]
}
EOF

curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d @request.json
# [END paths['/{api_version}/interactions'].post:document_resolution]
}

sample_api_version_interactions_post_document_office() {
# [START paths['/{api_version}/interactions'].post:document_office]
# [setup]
curl -fsSL -o demo.docx https://calibre-ebook.com/downloads/demos/demo.docx
# [/setup]
cat > request.json <<EOF
{
  "model": "gemini-4-hydrogen",
  "input": [
    {"type": "text", "text": "Summarize the first page."},
    {
      "type": "document",
      "mime_type": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
      "data": "$(base64 -w0 demo.docx)",
      "processing": {
        "type": "static",
        "page_options": {"start_page": 1, "end_page": 1}
      }
    }
  ]
}
EOF

curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d @request.json
# [END paths['/{api_version}/interactions'].post:document_office]
}

sample_api_version_interactions_post_document_spreadsheet() {
# [START paths['/{api_version}/interactions'].post:document_spreadsheet]
# [setup]
curl -fsSL -o financials.xlsx 'https://go.microsoft.com/fwlink/?LinkID=521962'
# [/setup]
cat > request.json <<EOF
{
  "model": "gemini-4-hydrogen",
  "input": [
    {"type": "text", "text": "Which country has the highest sales?"},
    {
      "type": "document",
      "mime_type": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
      "data": "$(base64 -w0 financials.xlsx)",
      "processing": {
        "type": "static",
        "spreadsheet_options": {
          "sheet_index": 1,
          "visible_cells": "A1:P50",
          "content_layers": ["data", "formulas"]
        }
      }
    }
  ]
}
EOF

curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d @request.json
# [END paths['/{api_version}/interactions'].post:document_spreadsheet]
}

sample_api_version_interactions_post_long_decode_background() {
# [START paths['/{api_version}/interactions'].post:long_decode_background]
ID=$(curl -s -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-4-hydrogen",
    "input": "Write a detailed proof that there are infinitely many prime numbers.",
    "background": true,
    "generation_config": {
      "max_output_tokens": 262144,
      "thinking_level": "high"
    }
  }' | jq -r '.id')

while true; do
  RESP=$(curl -s "https://generativelanguage.googleapis.com/v1beta/interactions/$ID" \
    -H "x-goog-api-key: $GEMINI_API_KEY")
  STATUS=$(echo "$RESP" | jq -r '.status')
  if [[ "$STATUS" != "in_progress" && "$STATUS" != "queued" ]]; then
    echo "$RESP" | jq -r '[.steps[]? | select(.type == "model_output") | .content[]? | select(.type == "text") | .text] | join("")'
    break
  fi
  sleep 5
done
# [END paths['/{api_version}/interactions'].post:long_decode_background]
}

sample_api_version_interactions_post_continuation() {
# [START paths['/{api_version}/interactions'].post:continuation]
RESP=$(curl -s -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-4-hydrogen",
    "input": "Write a detailed proof that there are infinitely many prime numbers.",
    "generation_config": {
      "max_output_tokens": 262144,
      "thinking_level": "high"
    }
  }')

while [[ "$(echo "$RESP" | jq -r '.status')" == "requires_continuation" ]]; do
  echo "$RESP" | jq -rj '[.steps[]? | select(.type == "model_output") | .content[]? | select(.type == "text") | .text] | join("")'
  PREV_ID=$(echo "$RESP" | jq -r '.id // empty')
  TOKEN=$(echo "$RESP" | jq -r '.continuation_token // empty')
  [[ -n "$PREV_ID" && -n "$TOKEN" ]] || break
  PAYLOAD=$(jq -n --arg prev_id "$PREV_ID" --arg token "$TOKEN" '{
    model: "gemini-4-hydrogen",
    previous_interaction_id: $prev_id,
    continuation_token: $token,
    generation_config: {
      max_output_tokens: 262144,
      thinking_level: "high"
    }
  }')
  RESP=$(curl -s -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
    -H "x-goog-api-key: $GEMINI_API_KEY" \
    -H "Content-Type: application/json" \
    -d "$PAYLOAD")
done

echo "$RESP" | jq -r '[.steps[]? | select(.type == "model_output") | .content[]? | select(.type == "text") | .text] | join("")'
# [END paths['/{api_version}/interactions'].post:continuation]
}

sample_schema_ToolSearch_tool_search() {
# [START components.schemas.ToolSearch:tool_search]
curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-4-hydrogen",
    "input": "Convert 100 USD to EUR.",
    "tools": [
      {"type": "tool_search"},
      {
        "type": "function",
        "name": "convert_currency",
        "description": "Convert an amount from one currency to another.",
        "defer_loading": true,
        "parameters": {
          "type": "object",
          "properties": {
            "amount": {"type": "number"},
            "to": {"type": "string"}
          },
          "required": ["amount", "to"]
        }
      }
    ]
  }'
# [END components.schemas.ToolSearch:tool_search]
}

sample_api_version_interactions_post_tool_search() {
# [START paths['/{api_version}/interactions'].post:tool_search]
curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-4-hydrogen",
    "input": "Check the temperature in London and convert 100 USD to EUR.",
    "tools": [
      {"type": "tool_search"},
      {
        "type": "function",
        "name": "convert_currency",
        "description": "Convert an amount from one currency to another.",
        "defer_loading": true,
        "parameters": {
          "type": "object",
          "properties": {
            "amount": {"type": "number"},
            "to": {"type": "string"}
          },
          "required": ["amount", "to"]
        }
      },
      {
        "type": "mcp_server",
        "name": "weather_service",
        "url": "https://gemini-api-demos.uc.r.appspot.com/mcp",
        "defer_loading": true
      }
    ]
  }'
# [END paths['/{api_version}/interactions'].post:tool_search]
}

sample_api_version_interactions_post_thinking() {
# [START paths['/{api_version}/interactions'].post:thinking]
curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-4-neon",
    "input": "Audit a distributed payment retry queue for race conditions and summarize the lock acquisition invariants.",
    "generation_config": {
      "thinking_level": "xhigh",
      "thinking_summaries": "auto"
    }
  }'
# [END paths['/{api_version}/interactions'].post:thinking]
}

sample_api_version_interactions_post_antigravity_model() {
# [START paths['/{api_version}/interactions'].post:antigravity_model]
curl -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "agent": "antigravity-preview-09-2026",
    "input": "Summarize the key differences between functional and object-oriented programming.",
    "environment": "remote",
    "agent_config": {
      "type": "antigravity",
      "model": "gemini-4-carbon"
    }
  }'
# [END paths['/{api_version}/interactions'].post:antigravity_model]
}

sample_api_version_interactions_post_image_generation() {
# [START paths['/{api_version}/interactions'].post:image_generation]
curl -s -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-nano-banana-3",
    "input": "Create a picture of a nano banana dish in a fancy restaurant with a Gemini theme."
  }' | jq -r '[.steps[] | select(.type=="model_output") | .content[] | select(.type=="image")] | last | .data' | base64 --decode > generated_image.png
# [END paths['/{api_version}/interactions'].post:image_generation]
}

sample_api_version_interactions_post_speech_generation() {
# [START paths['/{api_version}/interactions'].post:speech_generation]
curl -s -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-3.8-flash-tts",
    "input": [{
      "type": "user_input",
      "content": [{
        "type": "text",
        "text": "Have a wonderful day!",
        "annotations": [{
          "type": "speech_metadata",
          "style": "cheerful and friendly"
        }]
      }]
    }],
    "response_format": {"type": "audio"},
    "generation_config": {
      "speech_config": [{"voice": "Kore"}]
    }
  }' | jq -r '[.steps[] | select(.type=="model_output") | .content[] | select(.type=="audio")] | last | .data' | base64 --decode > out.wav
# [END paths['/{api_version}/interactions'].post:speech_generation]
}

sample_api_version_interactions_post_video_generation() {
# [START paths['/{api_version}/interactions'].post:video_generation]
curl -s -X POST https://generativelanguage.googleapis.com/v1beta/interactions \
  -H "x-goog-api-key: $GEMINI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-omni-1.2-flash",
    "input": "A marble rolling fast on a chain reaction style track, continuous smooth shot."
  }' | jq -r '[.steps[] | select(.type=="model_output") | .content[] | select(.type=="video")] | last | .data' | base64 --decode > marble.mp4
# [END paths['/{api_version}/interactions'].post:video_generation]
}
