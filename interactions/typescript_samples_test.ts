/**
 * @license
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

import * as fs from 'fs';
import * as os from 'os';
import * as path from 'path';

import {GoogleGenAI} from '@google/genai';

describe('Interactions API TypeScript Samples', () => {
  it('api version agents get list', async () => {
    // [START paths['/{api_version}/agents'].get:list]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const agents = await ai.agents.list();
    for (const agent of agents.agents ?? []) {
      console.log(agent.id);
    }
    // [END paths['/{api_version}/agents'].get:list]
  });

  it('api version agents post create', async () => {
    // [START paths['/{api_version}/agents'].post:create]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const agentId = `research-assistant-${crypto.randomUUID().slice(0, 8)}`;
    const agent = await ai.agents.create({
      id: agentId,
      base_agent: 'antigravity-preview-09-2026',
      description: 'A helpful research assistant.',
      system_instruction: 'You are a helpful research assistant.',
      base_environment: 'remote',
      tools: [{type: 'google_search'}],
    });
    if (!agent.id) {
      throw new Error('Agent creation failed: ID is undefined');
    }
    console.log(agent.id);

    // [cleanup]
    await ai.agents.delete(agent.id);
    // [/cleanup]
    // [END paths['/{api_version}/agents'].post:create]
  });

  it('api version agents post with sources', async () => {
    // [START paths['/{api_version}/agents'].post:with_sources]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const agentId = `data-analyst-${crypto.randomUUID().slice(0, 8)}`;
    const agent = await ai.agents.create({
      id: agentId,
      base_agent: 'antigravity-preview-09-2026',
      system_instruction:
        'You are a data analyst. Always include visualizations and export results as PDF.',
      base_environment: {
        type: 'remote',
        sources: [
          {
            type: 'inline',
            target: '.agents/AGENTS.md',
            content:
              'Always use matplotlib for charts. Include a summary table in every report.',
          },
          {
            type: 'repository',
            source: 'https://github.com/my-org/analysis-templates',
            target: '/workspace/templates',
          },
        ],
      },
    });
    console.log(`Created agent: ${agent.id}`);

    // [cleanup]
    if (agent.id) await ai.agents.delete(agent.id);
    // [/cleanup]
    // [END paths['/{api_version}/agents'].post:with_sources]
  });

  it('api version agents post fork from env', async () => {
    // [START paths['/{api_version}/agents'].post:fork_from_env]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});

    // Step 1: Set up the environment interactively.
    const interaction = await ai.interactions.create({
      agent: 'antigravity-preview-09-2026',
      input: 'Write a basic Hello World template to /workspace/template.py.',
      environment: 'remote',
    });

    // Step 2: Fork that environment into a named agent.
    const agentId = `my-data-analyst-${crypto.randomUUID().slice(0, 8)}`;
    const agent = await ai.agents.create({
      id: agentId,
      base_agent: 'antigravity-preview-09-2026',
      system_instruction:
        'You are a data analyst. Use the template at /workspace/template.py for all reports.',
      base_environment: interaction.environment_id,
    });
    console.log(`Forked agent: ${agent.id}`);

    // [cleanup]
    if (agent.id) await ai.agents.delete(agent.id);
    // [/cleanup]
    // [END paths['/{api_version}/agents'].post:fork_from_env]
  });

  it('api version agents id delete delete', async () => {
    // [START paths['/{api_version}/agents/{id}'].delete:delete]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});

    // [setup]
    const agentId = `delete-test-${crypto.randomUUID().slice(0, 8)}`;
    await ai.agents.create({
      id: agentId,
      base_agent: 'antigravity-preview-09-2026',
      description: 'Temporary agent for deletion.',
      base_environment: 'remote',
    });
    // [/setup]

    await ai.agents.delete(agentId);
    console.log('Agent deleted successfully.');
    // [END paths['/{api_version}/agents/{id}'].delete:delete]
  });

  it('api version agents id get get', async () => {
    // [START paths['/{api_version}/agents/{id}'].get:get]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});

    // [setup]
    const agentId = `test-agent-${crypto.randomUUID().slice(0, 8)}`;
    await ai.agents.create({
      id: agentId,
      base_agent: 'antigravity-preview-09-2026',
      description: 'A test agent.',
      base_environment: 'remote',
    });
    // [/setup]

    const agent = await ai.agents.get(agentId);
    if (!agent.id) {
      throw new Error('Agent retrieval failed: ID is undefined');
    }
    console.log(agent.id);

    // [cleanup]
    await ai.agents.delete(agent.id);
    // [/cleanup]
    // [END paths['/{api_version}/agents/{id}'].get:get]
  });

  it('api version environments get list', async () => {
    // [START paths['/{api_version}/environments'].get:list]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const response = await ai.environments.list();
    for (const env of response.environments ?? []) {
      console.log(env.id);
    }
    // [END paths['/{api_version}/environments'].get:list]
  });

  it('api version environments post create', async () => {
    // [START paths['/{api_version}/environments'].post:create]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const environment = await ai.environments.create({
      sources: [
        {
          type: 'inline',
          target: 'main.py',
          content: "print('Hello, World!')",
        },
      ],
    });
    if (!environment.id) {
      throw new Error('Environment creation failed: ID is undefined');
    }
    console.log(environment.id);

    // [cleanup]
    await ai.environments.delete(environment.id);
    // [/cleanup]
    // [END paths['/{api_version}/environments'].post:create]
  });

  it('api version environments post copy', async () => {
    // [START paths['/{api_version}/environments'].post:copy]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});

    // [setup]
    const sourceEnv = await ai.environments.create({
      sources: [{type: 'inline', target: 'main.py', content: "print('Hello')"}],
    });
    if (!sourceEnv.id) throw new Error('Failed to create source environment');
    // [/setup]

    const environment = await ai.environments.create({
      from_environment: sourceEnv.id,
    });
    if (!environment.id) {
      throw new Error('Environment creation failed: ID is undefined');
    }
    console.log(environment.id);

    // [cleanup]
    await ai.environments.delete(environment.id);
    await ai.environments.delete(sourceEnv.id);
    // [/cleanup]
    // [END paths['/{api_version}/environments'].post:copy]
  });

  it('api version environments environment files path get list files', async () => {
    // [START paths['/{api_version}/environments/{environment}/files/{path}'].get:list_files]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});

    // [setup]
    const created = await ai.environments.create({
      sources: [
        {type: 'inline', target: 'src/main.py', content: "print('Hello')"},
      ],
    });
    if (!created.id) throw new Error('Failed to create environment');
    // [/setup]

    const response = await ai.environments.files.list({
      environment: created.id,
      path: 'src',
    });
    for (const file of response.files ?? []) {
      console.log(file.name, file.type, file.size_bytes);
    }

    // [cleanup]
    await ai.environments.delete(created.id);
    // [/cleanup]
    // [END paths['/{api_version}/environments/{environment}/files/{path}'].get:list_files]
  });

  it('api version environments environment files path get get file', async () => {
    // [START paths['/{api_version}/environments/{environment}/files/{path}'].get:get_file]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});

    // [setup]
    const created = await ai.environments.create({
      sources: [{type: 'inline', target: 'main.py', content: "print('Hello')"}],
    });
    if (!created.id) throw new Error('Failed to create environment');
    // [/setup]

    const response = await ai.environments.files.list({
      environment: created.id,
      path: 'main.py',
    });
    for (const file of response.files ?? []) {
      console.log(file.name, file.size_bytes);
    }

    // [cleanup]
    await ai.environments.delete(created.id);
    // [/cleanup]
    // [END paths['/{api_version}/environments/{environment}/files/{path}'].get:get_file]
  });

  it('api version environments id delete delete', async () => {
    // [START paths['/{api_version}/environments/{id}'].delete:delete]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});

    // [setup]
    const created = await ai.environments.create({
      sources: [{type: 'inline', target: 'main.py', content: "print('Hello')"}],
    });
    if (!created.id) throw new Error('Failed to create environment');
    // [/setup]

    await ai.environments.delete(created.id);
    console.log('Environment deleted successfully.');
    // [END paths['/{api_version}/environments/{id}'].delete:delete]
  });

  it('api version environments id get get', async () => {
    // [START paths['/{api_version}/environments/{id}'].get:get]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});

    // [setup]
    const created = await ai.environments.create({
      sources: [{type: 'inline', target: 'main.py', content: "print('Hello')"}],
    });
    if (!created.id) throw new Error('Failed to create environment');
    // [/setup]

    const environment = await ai.environments.get(created.id);
    console.log(environment.id);

    // [cleanup]
    await ai.environments.delete(created.id);
    // [/cleanup]
    // [END paths['/{api_version}/environments/{id}'].get:get]
  });

  it('api version interactions post simple', async () => {
    // [START paths['/{api_version}/interactions'].post:simple]

    const ai = new GoogleGenAI({});
    const interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      input: 'Hello, how are you?',
    });
    console.log(interaction.output_text);
    // [END paths['/{api_version}/interactions'].post:simple]
  });

  it('api version interactions post multi turn', async () => {
    // [START paths['/{api_version}/interactions'].post:multi_turn]

    const ai = new GoogleGenAI({});
    const interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      input: [
        {type: 'user_input', content: [{type: 'text', text: 'Hello'}]},
        {
          type: 'model_output',
          content: [
            {type: 'text', text: 'Hi there! How can I help you today?'},
          ],
        },
        {
          type: 'user_input',
          content: [{type: 'text', text: 'What is the capital of France?'}],
        },
      ],
    });
    console.log(interaction.output_text);
    // [END paths['/{api_version}/interactions'].post:multi_turn]
  });

  it('api version interactions post multimodal image', async () => {
    // [START paths['/{api_version}/interactions'].post:multimodal_image]

    const ai = new GoogleGenAI({});
    const interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      input: [
        {type: 'text', text: 'What is in this picture?'},
        {type: 'image', data: 'BASE64_ENCODED_IMAGE', mime_type: 'image/png'},
      ],
    });
    console.log(interaction.output_text);
    // [END paths['/{api_version}/interactions'].post:multimodal_image]
  });

  it('api version interactions post function calling', async () => {
    // [START paths['/{api_version}/interactions'].post:function_calling]

    const ai = new GoogleGenAI({});
    const interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      tools: [
        {
          type: 'function',
          name: 'get_weather',
          description: 'Get the current weather in a given location',
          parameters: {
            type: 'object',
            properties: {
              location: {
                type: 'string',
                description: 'The city and state, e.g. San Francisco, CA',
              },
            },
            required: ['location'],
          },
        },
      ],
      input: 'What is the weather like in Boston, MA?',
    });
    console.log(interaction.steps.at(-1));
    // [END paths['/{api_version}/interactions'].post:function_calling]
  });

  it('api version interactions post deep research', async () => {
    // [START paths['/{api_version}/interactions'].post:deep_research]

    const ai = new GoogleGenAI({});
    const interaction = await ai.interactions.create({
      agent: 'deep-research-preview-04-2026',
      input: 'find a cure to cancer',
      background: true,
    });
    console.log(interaction.status);
    // [END paths['/{api_version}/interactions'].post:deep_research]
  });

  it('api version interactions post antigravity', async () => {
    // [START paths['/{api_version}/interactions'].post:antigravity]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const interaction = await ai.interactions.create({
      agent: 'antigravity-preview-09-2026',
      input:
        'Read Hacker News, summarize the top 5 stories, and save results as a markdown file.',
      environment: 'remote',
    });
    console.log(interaction.output_text);
    // [END paths['/{api_version}/interactions'].post:antigravity]
  });

  it('api version interactions post reuse env', async () => {
    // [START paths['/{api_version}/interactions'].post:reuse_env]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});

    // Step 1: Create an interaction with a fresh remote environment.
    const interaction = await ai.interactions.create({
      agent: 'antigravity-preview-09-2026',
      input: 'Write a hello world script at /workspace/hello.py.',
      environment: 'remote',
    });
    console.log(`Environment ID: ${interaction.environment_id}`);

    // Step 2: Reuse the same environment in a follow-up interaction.
    const interaction2 = await ai.interactions.create({
      agent: 'antigravity-preview-09-2026',
      input: 'Modify the script to accept a name argument and greet the user.',
      environment: interaction.environment_id,
      previous_interaction_id: interaction.id,
    });
    console.log(interaction2.output_text);
    // [END paths['/{api_version}/interactions'].post:reuse_env]
  });

  it('api version interactions post with sources', async () => {
    // [START paths['/{api_version}/interactions'].post:with_sources]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const interaction = await ai.interactions.create({
      agent: 'antigravity-preview-09-2026',
      input: 'List all files under /workspace and summarize what you find.',
      environment: {
        type: 'remote',
        sources: [
          {
            type: 'repository',
            source: 'https://github.com/octocat/Spoon-Knife',
            target: '/workspace/repo',
          },
          {
            type: 'inline',
            content: 'Focus on Python files only.',
            target: '/workspace/notes.txt',
          },
        ],
      },
    });
    console.log(interaction.output_text);
    // [END paths['/{api_version}/interactions'].post:with_sources]
  });

  it('api version interactions post custom agent', async () => {
    // [START paths['/{api_version}/interactions'].post:custom_agent]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});

    // Step 1: Create a custom agent.
    const agentId = `code-reviewer-${crypto.randomUUID().slice(0, 8)}`;
    await ai.agents.create({
      id: agentId,
      base_agent: 'antigravity-preview-09-2026',
      system_instruction:
        'You are a senior code reviewer. Check every file for bugs, style issues, and security vulnerabilities.',
      base_environment: {
        type: 'remote',
        sources: [
          {
            type: 'repository',
            source: 'https://github.com/octocat/Spoon-Knife',
            target: '/workspace/repo',
          },
        ],
      },
    });

    // Step 2: Use the custom agent.
    const result = await ai.interactions.create({
      agent: agentId,
      input:
        'Review the latest changes in /workspace/repo/src and file a summary.',
      environment: 'remote',
    });
    console.log(result.output_text);

    // [cleanup]
    await ai.agents.delete(agentId);
    // [/cleanup]
    // [END paths['/{api_version}/interactions'].post:custom_agent]
  });

  it('api version interactions id delete delete', async () => {
    // [START paths['/{api_version}/interactions/{id}'].delete:delete]

    const ai = new GoogleGenAI({});

    // [setup]
    const created = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      input: 'Hello',
    });
    // [/setup]

    await ai.interactions.delete(created.id);
    console.log('Interaction deleted successfully.');
    // [END paths['/{api_version}/interactions/{id}'].delete:delete]
  });

  it('api version interactions id get get', async () => {
    // [START paths['/{api_version}/interactions/{id}'].get:get]

    const ai = new GoogleGenAI({});

    // [setup]
    const created = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      input: 'Say hello.',
    });
    // [/setup]

    const interaction = await ai.interactions.get(created.id);
    console.log(interaction.status);
    // [END paths['/{api_version}/interactions/{id}'].get:get]
  });

  it('api version interactions id cancel post cancel', async () => {
    // [START paths['/{api_version}/interactions/{id}/cancel'].post:cancel]

    const ai = new GoogleGenAI({});

    // Start a background interaction so it stays in-progress.
    const created = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      input: 'Write a long essay about the history of computing.',
      tools: [{type: 'computer_use'}],
      background: true,
    });

    // Cancel the in-progress interaction.
    const interaction = await ai.interactions.cancel(created.id);
    console.log(interaction.status);
    // [END paths['/{api_version}/interactions/{id}/cancel'].post:cancel]
  });

  it('schema CodeExecution code execution', async () => {
    // [START components.schemas.CodeExecution:code_execution]

    const ai = new GoogleGenAI({});
    const interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      tools: [{type: 'code_execution'}],
      input: 'Calculate the first 10 Fibonacci numbers',
    });
    console.log(interaction.output_text);
    // [END components.schemas.CodeExecution:code_execution]
  });

  it('schema ComputerUse computer use', async () => {
    // [START components.schemas.ComputerUse:computer_use]

    const ai = new GoogleGenAI({});
    const interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      tools: [{type: 'computer_use'}],
      input: 'Find a flight to Tokyo',
    });
    console.log(interaction.output_text);
    // [END components.schemas.ComputerUse:computer_use]
  });

  it('schema FileSearch file search', async () => {
    // [START components.schemas.FileSearch:file_search]

    const ai = new GoogleGenAI({});

    // Create a file search store so we have a valid one to use.
    const store = await ai.fileSearchStores.create({});
    if (!store.name) {
      throw new Error('Store creation failed: Name is undefined');
    }

    const interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      tools: [
        {
          type: 'file_search',
          file_search_store_names: [store.name],
        },
      ],
      input: 'What documents are available?',
    });
    console.log(interaction.output_text);

    // [cleanup]
    await ai.fileSearchStores.delete({name: store.name});
    // [/cleanup]
    // [END components.schemas.FileSearch:file_search]
  });

  it('schema Function function calling', async () => {
    // [START components.schemas.Function:function_calling]

    const ai = new GoogleGenAI({});
    const interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      tools: [
        {
          type: 'function',
          name: 'get_weather',
          description: 'Get the current weather in a given location',
          parameters: {
            type: 'object',
            properties: {
              location: {
                type: 'string',
                description: 'The city and state, e.g. San Francisco, CA',
              },
            },
            required: ['location'],
          },
        },
      ],
      input: 'What is the weather like in Boston?',
    });
    console.log(interaction.steps.at(-1));
    // [END components.schemas.Function:function_calling]
  });

  it('schema GoogleMaps google maps', async () => {
    // [START components.schemas.GoogleMaps:google_maps]

    const ai = new GoogleGenAI({});
    const interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      tools: [
        {
          type: 'google_maps',
          latitude: 37.7749,
          longitude: -122.4194,
        },
      ],
      input: 'What is the best food near me?',
    });
    console.log(interaction.output_text);
    // [END components.schemas.GoogleMaps:google_maps]
  });

  it('schema GoogleSearch google search', async () => {
    // [START components.schemas.GoogleSearch:google_search]

    const ai = new GoogleGenAI({});
    const interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      tools: [{type: 'google_search'}],
      input: 'Who is the current president of France?',
    });
    console.log(interaction.output_text);
    // [END components.schemas.GoogleSearch:google_search]
  });

  it('schema McpServer mcp server', async () => {
    // [START components.schemas.McpServer:mcp_server]

    const ai = new GoogleGenAI({});
    const interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      tools: [
        {
          type: 'mcp_server',
          name: 'weather_service',
          url: 'https://gemini-api-demos.uc.r.appspot.com/mcp',
        },
      ],
      input: 'Today is 12-05-2025, what is the temperature today in London?',
    });
    console.log(interaction.output_text);
    // [END components.schemas.McpServer:mcp_server]
  });

  it('schema UrlContext url context', async () => {
    // [START components.schemas.UrlContext:url_context]

    const ai = new GoogleGenAI({});
    const interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      tools: [{type: 'url_context'}],
      input: 'Summarize https://www.example.com',
    });
    console.log(interaction.output_text);
    // [END components.schemas.UrlContext:url_context]
  });

  it('api version voices get list', async () => {
    // [START paths['/{api_version}/voices'].get:list]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const response = await ai.voices.list();
    for (const voice of response.voices ?? []) {
      console.log(voice.id, voice.display_name);
    }
    // [END paths['/{api_version}/voices'].get:list]
  });

  it('api version voices post create', async () => {
    // [START paths['/{api_version}/voices'].post:create]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const voice = await ai.voices.create({
      store: true,
      voice: {
        type: 'prompted',
        display_name: 'Warm Narrator',
        language_code: 'en-US',
        prompted: {
          input: 'A warm, friendly narrator voice with a calm pace.',
        },
      },
    });
    console.log(voice.id);

    // [cleanup]
    if (voice.id) {
      await ai.voices.delete(voice.id);
    }
    // [/cleanup]
    // [END paths['/{api_version}/voices'].post:create]
  });

  it('api version voices voicesId get get', async () => {
    // [START paths['/{api_version}/voices/{voicesId}'].get:get]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const voice = await ai.voices.get('voice_abc123');
    console.log(voice.id, voice.display_name);
    // [END paths['/{api_version}/voices/{voicesId}'].get:get]
  });

  it('api version voices voicesId delete delete', async () => {
    // [START paths['/{api_version}/voices/{voicesId}'].delete:delete]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    await ai.voices.delete('voice_abc123');
    // [END paths['/{api_version}/voices/{voicesId}'].delete:delete]
  });

  it('api version triggers post create', async () => {
    // [START paths['/{api_version}/triggers'].post:create]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const trigger = await ai.triggers.create({
      schedule: '0 9 * * *',
      time_zone: 'America/New_York',
      interaction: {
        agent: 'antigravity-preview-09-2026',
        input: 'Summarize top news stories.',
        environment: 'remote',
      },
    });
    console.log(trigger.id, trigger.interaction.agent);

    // [cleanup]
    if (trigger.id) {
      await ai.triggers.delete(trigger.id);
    }
    // [/cleanup]
    // [END paths['/{api_version}/triggers'].post:create]
  });

  it('api version decisions post noul', async () => {
    // [START paths['/{api_version}/decisions'].post:noul]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const response = await ai.decisions.create({
      model: 'gemini-decision-2',
      input:
        'Customer message: Hi, I was charged twice for my monthly subscription this morning. Can you refund the duplicate charge?',
      questions: {
        needs_billing_refund: {
          type: 'noul',
          instructions:
            'Determine whether the customer is requesting a billing refund.',
          criteria: {
            true_description:
              'The customer explicitly asks for a refund or reversal of a charge.',
            false_description:
              'The customer is asking a general question or reporting a non-billing issue.',
          },
        },
      },
    });
    const answer = response.answers?.['needs_billing_refund'];
    if (answer?.type === 'noul') {
      console.log(`P(true)=${answer.noul}, confidence=${answer.confidence}`);
    }
    // [END paths['/{api_version}/decisions'].post:noul]
    expect(answer?.type).toBe('noul');
    if (answer?.type === 'noul') {
      expect(answer.noul).toBeGreaterThan(0.5);
      expect(answer.confidence).toBeGreaterThan(0.5);
    }
  });

  it('api version decisions post choice', async () => {
    // [START paths['/{api_version}/decisions'].post:choice]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const response = await ai.decisions.create({
      model: 'gemini-decision-2',
      input:
        'Customer message: Every time I click Export to PDF, the app freezes and crashes with error code 504.',
      questions: {
        ticket_route: {
          type: 'choice',
          instructions:
            'Route the support ticket to the most appropriate team.',
          criteria: {
            billing:
              'Invoices, charges, refunds, or subscription plan changes.',
            technical_support:
              'Bugs, crashes, errors, or product functionality issues.',
            account_access:
              'Login, password reset, or two-factor authentication issues.',
          },
        },
      },
    });
    const answer = response.answers?.['ticket_route'];
    if (answer?.type === 'choice') {
      console.log(
        `choice=${answer.choice}, confidence=${answer.confidence}`,
        answer.probabilities,
      );
    }
    // [END paths['/{api_version}/decisions'].post:choice]
    expect(answer?.type).toBe('choice');
    if (answer?.type === 'choice') {
      expect(answer.choice).toBe('technical_support');
      expect(answer.probabilities['technical_support']).toBeGreaterThan(0.5);
    }
  });

  it('api version decisions post score', async () => {
    // [START paths['/{api_version}/decisions'].post:score]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const response = await ai.decisions.create({
      model: 'gemini-decision-2',
      input:
        'Draft reply: Duplicate charge refunded ($19.99) to your Visa ending in 4242. It will appear on your statement within 3-5 business days.',
      questions: {
        clarity: {
          type: 'score',
          instructions:
            'Score the clarity and actionability of the customer support reply.',
          criteria: [
            'Unclear, confusing, or missing key details.',
            'Partially clear, but leaves important questions unanswered.',
            'Clear, concise, and gives concrete details and timeline.',
          ],
        },
      },
    });
    const answer = response.answers?.['clarity'];
    if (answer?.type === 'score') {
      console.log(
        `score=${answer.score}, confidence=${answer.confidence}`,
        answer.probabilities,
      );
    }
    // [END paths['/{api_version}/decisions'].post:score]
    expect(answer?.type).toBe('score');
    if (answer?.type === 'score') {
      expect(answer.score).toBeGreaterThan(1.0);
      expect(Object.keys(answer.probabilities).length).toBe(3);
    }
  });

  it('api version decisions post batch', async () => {
    // [START paths['/{api_version}/decisions'].post:batch]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const response = await ai.decisions.create({
      model: 'gemini-decision-2',
      input:
        'Customer message: Production API requests have been failing with 503 errors for the past 20 minutes, blocking all checkout traffic!',
      questions: {
        is_outage: {
          type: 'noul',
          instructions:
            'Determine whether the customer is reporting an active production outage.',
        },
        priority: {
          type: 'choice',
          instructions: 'Select the incident priority level.',
          criteria: {
            p1_critical: 'Production outage blocking core business traffic.',
            p2_high: 'Major feature degraded with a workaround available.',
            p3_normal: 'Minor bug or general question.',
          },
        },
        urgency: {
          type: 'score',
          instructions: 'Rate the urgency of immediate escalation.',
          criteria: [
            'Routine inquiry, standard SLA.',
            'Time-sensitive issue needing same-day follow-up.',
            'Immediate escalation required for active production impact.',
          ],
        },
      },
    });
    for (const [questionId, answer] of Object.entries(response.answers ?? {})) {
      if (answer.type === 'noul') {
        console.log(`${questionId}: P(true)=${answer.noul}`);
      } else if (answer.type === 'choice') {
        console.log(`${questionId}: choice=${answer.choice}`);
      } else if (answer.type === 'score') {
        console.log(`${questionId}: score=${answer.score}`);
      }
    }
    // [END paths['/{api_version}/decisions'].post:batch]
    const outage = response.answers?.['is_outage'];
    expect(outage?.type).toBe('noul');
    if (outage?.type === 'noul') {
      expect(outage.noul).toBeGreaterThan(0.5);
    }
    const priority = response.answers?.['priority'];
    expect(priority?.type).toBe('choice');
    if (priority?.type === 'choice') {
      expect(priority.choice).toBe('p1_critical');
    }
    const urgency = response.answers?.['urgency'];
    expect(urgency?.type).toBe('score');
    if (urgency?.type === 'score') {
      expect(urgency.score).toBeGreaterThan(1.0);
    }
  });
});

describe('Document processing samples (go/genai-api-rfc-201)', () => {
  let originalCwd = '';
  let originalTimeout = 0;

  // Uploading and processing documents can take longer than the default.
  beforeAll(() => {
    originalTimeout = jasmine.DEFAULT_TIMEOUT_INTERVAL;
    jasmine.DEFAULT_TIMEOUT_INTERVAL = 300000;
  });

  afterAll(() => {
    jasmine.DEFAULT_TIMEOUT_INTERVAL = originalTimeout;
  });

  // The samples read and write files relative to the working directory.
  beforeEach(() => {
    originalCwd = process.cwd();
    process.chdir(fs.mkdtempSync(path.join(os.tmpdir(), 'document-samples-')));
  });

  afterEach(() => {
    process.chdir(originalCwd);
  });

  it('api version interactions post document', async () => {
    // [START paths['/{api_version}/interactions'].post:document]

    // [setup]
    const response = await fetch(
      'https://www.berkshirehathaway.com/letters/2023ltr.pdf',
    );
    if (!response.ok) {
      throw new Error(`Download failed: ${response.status}`);
    }
    fs.writeFileSync(
      'report.pdf',
      new Uint8Array(await response.arrayBuffer()),
    );
    // [/setup]

    const ai = new GoogleGenAI({});
    const interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      input: [
        {type: 'text', text: 'Summarize this document.'},
        {
          type: 'document',
          data: fs.readFileSync('report.pdf', 'base64'),
          mime_type: 'application/pdf',
        },
      ],
    });
    console.log(interaction.output_text);
    // [END paths['/{api_version}/interactions'].post:document]
    expect(interaction.status).toBe('completed');
    expect(interaction.output_text).toBeTruthy();
  });

  it('api version interactions post document page range', async () => {
    // [START paths['/{api_version}/interactions'].post:document_page_range]

    // [setup]
    const response = await fetch(
      'https://www.berkshirehathaway.com/letters/2023ltr.pdf',
    );
    if (!response.ok) {
      throw new Error(`Download failed: ${response.status}`);
    }
    fs.writeFileSync(
      'report.pdf',
      new Uint8Array(await response.arrayBuffer()),
    );
    // [/setup]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      input: [
        {type: 'text', text: 'Summarize these pages.'},
        {
          type: 'document',
          data: fs.readFileSync('report.pdf', 'base64'),
          mime_type: 'application/pdf',
          // Only send pages 2 through 3 (1-indexed, inclusive).
          processing: {
            type: 'static',
            page_options: {start_page: 2, end_page: 3},
          },
        },
      ],
    });
    console.log(interaction.output_text);
    // [END paths['/{api_version}/interactions'].post:document_page_range]
    expect(interaction.status).toBe('completed');
    expect(interaction.output_text).toBeTruthy();
  });

  it('api version interactions post document text only', async () => {
    // [START paths['/{api_version}/interactions'].post:document_text_only]

    // [setup]
    const response = await fetch(
      'https://www.berkshirehathaway.com/letters/2023ltr.pdf',
    );
    if (!response.ok) {
      throw new Error(`Download failed: ${response.status}`);
    }
    fs.writeFileSync(
      'report.pdf',
      new Uint8Array(await response.arrayBuffer()),
    );
    // [/setup]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      input: [
        {type: 'text', text: 'List the section headings.'},
        {
          type: 'document',
          data: fs.readFileSync('report.pdf', 'base64'),
          mime_type: 'application/pdf',
          // Send the extracted page text, without page images.
          processing: {
            type: 'static',
            page_options: {content_layers: ['page_text']},
          },
        },
      ],
    });
    console.log(interaction.output_text);
    // [END paths['/{api_version}/interactions'].post:document_text_only]
    expect(interaction.status).toBe('completed');
    expect(interaction.output_text).toBeTruthy();
  });

  it('api version interactions post document resolution', async () => {
    // [START paths['/{api_version}/interactions'].post:document_resolution]

    // [setup]
    const response = await fetch(
      'https://www.berkshirehathaway.com/letters/2023ltr.pdf',
    );
    if (!response.ok) {
      throw new Error(`Download failed: ${response.status}`);
    }
    fs.writeFileSync(
      'report.pdf',
      new Uint8Array(await response.arrayBuffer()),
    );
    // [/setup]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      input: [
        {type: 'text', text: 'Which pages contain tables?'},
        {
          type: 'document',
          data: fs.readFileSync('report.pdf', 'base64'),
          mime_type: 'application/pdf',
          // Skim the page images at low resolution.
          resolution: 'low',
          processing: {
            type: 'static',
            page_options: {content_layers: ['page_image']},
          },
        },
      ],
    });
    console.log(interaction.output_text);
    // [END paths['/{api_version}/interactions'].post:document_resolution]
    expect(interaction.status).toBe('completed');
    expect(interaction.output_text).toBeTruthy();
  });

  it('api version interactions post document office', async () => {
    // [START paths['/{api_version}/interactions'].post:document_office]

    // [setup]
    const response = await fetch(
      'https://calibre-ebook.com/downloads/demos/demo.docx',
    );
    if (!response.ok) {
      throw new Error(`Download failed: ${response.status}`);
    }
    fs.writeFileSync('demo.docx', new Uint8Array(await response.arrayBuffer()));
    // [/setup]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      input: [
        {type: 'text', text: 'Summarize the first page.'},
        {
          type: 'document',
          data: fs.readFileSync('demo.docx', 'base64'),
          mime_type:
            'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
          processing: {
            type: 'static',
            page_options: {start_page: 1, end_page: 1},
          },
        },
      ],
    });
    console.log(interaction.output_text);
    // [END paths['/{api_version}/interactions'].post:document_office]
    expect(interaction.status).toBe('completed');
    expect(interaction.output_text).toBeTruthy();
  });

  it('api version interactions post document spreadsheet', async () => {
    // [START paths['/{api_version}/interactions'].post:document_spreadsheet]

    // [setup]
    const response = await fetch(
      'https://go.microsoft.com/fwlink/?LinkID=521962',
    );
    if (!response.ok) {
      throw new Error(`Download failed: ${response.status}`);
    }
    fs.writeFileSync(
      'financials.xlsx',
      new Uint8Array(await response.arrayBuffer()),
    );
    // [/setup]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      input: [
        {type: 'text', text: 'Which country has the highest sales?'},
        {
          type: 'document',
          data: fs.readFileSync('financials.xlsx', 'base64'),
          mime_type:
            'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
          processing: {
            type: 'static',
            spreadsheet_options: {
              sheet_index: 1,
              visible_cells: 'A1:P50',
              content_layers: ['data', 'formulas'],
            },
          },
        },
      ],
    });
    console.log(interaction.output_text);
    // [END paths['/{api_version}/interactions'].post:document_spreadsheet]
    expect(interaction.status).toBe('completed');
    expect(interaction.output_text).toBeTruthy();
  });
});

describe('Interactions feature samples', () => {
  let originalTimeout = 0;

  beforeAll(() => {
    originalTimeout = jasmine.DEFAULT_TIMEOUT_INTERVAL;
    jasmine.DEFAULT_TIMEOUT_INTERVAL = 300000;
  });

  afterAll(() => {
    jasmine.DEFAULT_TIMEOUT_INTERVAL = originalTimeout;
  });

  it('api version interactions post long decode background', async () => {
    // [START paths['/{api_version}/interactions'].post:long_decode_background]

    const ai = new GoogleGenAI({});
    let interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      input:
        'Write a detailed proof that there are infinitely many prime numbers.',
      background: true,
      generation_config: {
        max_output_tokens: 262144,
        thinking_level: 'high',
      },
    });

    while (
      interaction.status === 'in_progress' ||
      interaction.status === 'queued'
    ) {
      await new Promise((resolve) => setTimeout(resolve, 5000));
      interaction = await ai.interactions.get(interaction.id);
    }

    const text = (interaction.steps ?? [])
      .filter((step) => step.type === 'model_output')
      .flatMap((step) => step.content ?? [])
      .filter((content) => content.type === 'text')
      .map((content) => content.text)
      .join('');
    console.log(text);
    // [END paths['/{api_version}/interactions'].post:long_decode_background]
    expect(interaction.status).toBe('completed');
    expect(text).toBeTruthy();
  });

  it('api version interactions post automatic continuation', async () => {
    // [START paths['/{api_version}/interactions'].post:automatic_continuation]

    const ai = new GoogleGenAI({});
    const interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      input:
        'Write a detailed proof that there are infinitely many prime numbers.',
      automatic_continuation: true,
      generation_config: {
        max_output_tokens: 262144,
        thinking_level: 'high',
      },
    });
    console.log(interaction.output_text);
    // [END paths['/{api_version}/interactions'].post:automatic_continuation]
    expect(interaction.status).toBe('completed');
    expect(interaction.output_text).toBeTruthy();
  });

  it('api version interactions post continuation', async () => {
    // [START paths['/{api_version}/interactions'].post:continuation]

    const ai = new GoogleGenAI({});
    let interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      input:
        'Write a detailed proof that there are infinitely many prime numbers.',
      automatic_continuation: false,
      generation_config: {
        max_output_tokens: 262144,
        thinking_level: 'high',
      },
    });
    let text = interaction.output_text ?? '';

    while (
      interaction.status === 'requires_continuation' &&
      interaction.continuation_token
    ) {
      interaction = await ai.interactions.create({
        model: 'gemini-4-hydrogen',
        previous_interaction_id: interaction.id,
        continuation_token: interaction.continuation_token,
        automatic_continuation: false,
        generation_config: {
          max_output_tokens: 262144,
          thinking_level: 'high',
        },
      });
      text += interaction.output_text ?? '';
    }
    console.log(text);
    // [END paths['/{api_version}/interactions'].post:continuation]
    expect(interaction.status).toBe('completed');
    expect(text).toBeTruthy();
  });

  it('schema ToolSearch tool search', async () => {
    // [START components.schemas.ToolSearch:tool_search]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      input: 'Convert 100 USD to EUR.',
      tools: [
        {type: 'tool_search'},
        {
          type: 'function',
          name: 'convert_currency',
          description: 'Convert an amount from one currency to another.',
          defer_loading: true,
          parameters: {
            type: 'object',
            properties: {
              amount: {type: 'number'},
              to: {type: 'string'},
            },
            required: ['amount', 'to'],
          },
        },
      ],
    });
    for (const step of interaction.steps ?? []) {
      console.log(step.type);
    }
    // [END components.schemas.ToolSearch:tool_search]
    expect(interaction.steps?.length).toBeGreaterThan(0);
  });

  it('api version interactions post tool search', async () => {
    // [START paths['/{api_version}/interactions'].post:tool_search]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const interaction = await ai.interactions.create({
      model: 'gemini-4-hydrogen',
      input: 'Check the temperature in London and convert 100 USD to EUR.',
      tools: [
        {type: 'tool_search'},
        {
          type: 'function',
          name: 'convert_currency',
          description: 'Convert an amount from one currency to another.',
          defer_loading: true,
          parameters: {
            type: 'object',
            properties: {
              amount: {type: 'number'},
              to: {type: 'string'},
            },
            required: ['amount', 'to'],
          },
        },
        {
          type: 'mcp_server',
          name: 'weather_service',
          url: 'https://gemini-api-demos.uc.r.appspot.com/mcp',
          defer_loading: true,
        },
      ],
    });
    for (const step of interaction.steps ?? []) {
      console.log(step.type);
    }
    // [END paths['/{api_version}/interactions'].post:tool_search]
    expect(interaction.steps?.length).toBeGreaterThan(0);
  });

  it('api version interactions post thinking', async () => {
    // [START paths['/{api_version}/interactions'].post:thinking]

    const ai = new GoogleGenAI({});
    const interaction = await ai.interactions.create({
      model: 'gemini-4-neon',
      input:
        'Audit a distributed payment retry queue for race conditions and summarize the lock acquisition invariants.',
      generation_config: {
        thinking_level: 'xhigh',
        thinking_summaries: 'auto',
      },
    });
    for (const step of interaction.steps ?? []) {
      if (step.type === 'thought') {
        for (const block of step.summary ?? []) {
          if (block.type === 'text') {
            console.log(block.text);
          }
        }
      }
    }
    console.log(interaction.output_text);
    // [END paths['/{api_version}/interactions'].post:thinking]
    expect(interaction.status).toBe('completed');
    expect(interaction.output_text).toBeTruthy();
  });

  it('api version interactions post antigravity model', async () => {
    // [START paths['/{api_version}/interactions'].post:antigravity_model]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const interaction = await ai.interactions.create({
      agent: 'antigravity-preview-09-2026',
      input:
        'Summarize the key differences between functional and object-oriented programming.',
      environment: 'remote',
      agent_config: {
        type: 'antigravity',
        model: 'gemini-4-carbon',
      },
    });
    console.log(interaction.output_text);
    // [END paths['/{api_version}/interactions'].post:antigravity_model]
    expect(interaction.status).toBe('completed');
    expect(interaction.output_text).toBeTruthy();
  });
});

describe('Media generation samples', () => {
  let originalCwd = '';
  let originalTimeout = 0;

  beforeAll(() => {
    originalTimeout = jasmine.DEFAULT_TIMEOUT_INTERVAL;
    jasmine.DEFAULT_TIMEOUT_INTERVAL = 300000;
  });

  afterAll(() => {
    jasmine.DEFAULT_TIMEOUT_INTERVAL = originalTimeout;
  });

  // The samples write output files relative to the working directory.
  beforeEach(() => {
    originalCwd = process.cwd();
    process.chdir(fs.mkdtempSync(path.join(os.tmpdir(), 'media-samples-')));
  });

  afterEach(() => {
    process.chdir(originalCwd);
  });

  it('api version interactions post image generation', async () => {
    // [START paths['/{api_version}/interactions'].post:image_generation]

    const ai = new GoogleGenAI({});
    const interaction = await ai.interactions.create({
      model: 'gemini-nano-banana-3',
      input:
        'Create a picture of a nano banana dish in a fancy restaurant with a Gemini theme.',
    });
    if (interaction.output_image?.data) {
      fs.writeFileSync(
        'generated_image.png',
        interaction.output_image.data,
        'base64',
      );
    }
    // [END paths['/{api_version}/interactions'].post:image_generation]
    expect(interaction.status).toBe('completed');
    expect(interaction.output_image).toBeTruthy();
  });

  it('api version interactions post speech generation', async () => {
    // [START paths['/{api_version}/interactions'].post:speech_generation]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const interaction = await ai.interactions.create({
      model: 'gemini-3.8-flash-tts',
      input: [
        {
          type: 'user_input',
          content: [
            {
              type: 'text',
              text: 'Have a wonderful day!',
              annotations: [
                {
                  type: 'speech_metadata',
                  style: 'cheerful and friendly',
                },
              ],
            },
          ],
        },
      ],
      response_format: {type: 'audio'},
      generation_config: {
        speech_config: [{voice: 'Kore'}],
      },
    });
    if (interaction.output_audio?.data) {
      fs.writeFileSync('out.wav', interaction.output_audio.data, 'base64');
    }
    // [END paths['/{api_version}/interactions'].post:speech_generation]
    expect(interaction.status).toBe('completed');
    expect(interaction.output_audio).toBeTruthy();
  });

  it('api version interactions post video generation', async () => {
    // [START paths['/{api_version}/interactions'].post:video_generation]

    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const interaction = await ai.interactions.create({
      model: 'gemini-omni-1.2-flash',
      input:
        'A marble rolling fast on a chain reaction style track, continuous smooth shot.',
    });
    if (interaction.output_video?.data) {
      fs.writeFileSync('marble.mp4', interaction.output_video.data, 'base64');
    }
    // [END paths['/{api_version}/interactions'].post:video_generation]
    expect(interaction.status).toBe('completed');
    expect(interaction.output_video).toBeTruthy();
  });
});
