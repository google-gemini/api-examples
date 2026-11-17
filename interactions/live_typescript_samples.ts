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

// The samples use `omni-live`, an interactive world model: a `world_setup`
// event describes the world, the model streams it back as video and audio
// `step.delta` events, and `user_action` / `input` events steer it in real
// time.

import {GoogleGenAI, InteractionWebRTCTransport} from '@google/genai';

describe('Live Interactions API TypeScript Samples', () => {
  let originalTimeout = 0;

  beforeEach(() => {
    originalTimeout = jasmine.DEFAULT_TIMEOUT_INTERVAL;
    jasmine.DEFAULT_TIMEOUT_INTERVAL = 300000;
  });

  afterEach(() => {
    jasmine.DEFAULT_TIMEOUT_INTERVAL = originalTimeout;
  });

  it('interactions live websocket', async () => {
    // [START interactions_live_websocket]
    // Make sure to include the following import:
    // import {GoogleGenAI} from '@google/genai';
    const ai = new GoogleGenAI({apiVersion: 'v1beta'});

    // 1. Create a Live Interaction on the server.
    const interaction = await ai.interactions.create({model: 'omni-live'});

    // 2. Connect over a bidirectional WebSocket session and describe the world
    // to simulate.
    const session = await ai.interactions.connect(interaction.id);
    const frames = {video: 0, audio: 0};
    try {
      await session.send({
        event_type: 'world_setup',
        world_prompt: 'A serene alpine village at sunrise.',
      });

      // 3. The world streams back as base64 video (JPEG) and audio (PCM)
      // chunks. Steer it with keyboard actions while it plays.
      for await (const event of session.receive()) {
        if (event.event_type !== 'step.delta') continue;
        if (event.delta.type === 'audio') {
          frames.audio++;
        } else if (event.delta.type === 'video') {
          frames.video++;
          if (frames.video === 5) {
            await session.send({
              event_type: 'user_action',
              action: 'key_click',
              input: 'arrow_left',
            });
          } else if (frames.video === 10) {
            await session.send({
              event_type: 'user_action',
              action: 'key_click',
              input: 'arrow_right',
            });
          } else if (frames.video >= 15) {
            break;
          }
        }
      }

      // 4. Complete the interaction on the server and drain final usage.
      await session.complete();
      for await (const event of session.receive()) {
        if (event.event_type === 'interaction.completed') {
          if (event.usage?.total_tokens !== undefined) {
            console.log(`Total tokens: ${event.usage.total_tokens}`);
          }
          break;
        }
      }
    } finally {
      session.detach();
    }
    console.log(
      `Received ${frames.video} video and ${frames.audio} audio chunks.`,
    );
    // [END interactions_live_websocket]
    expect(frames.video).toBeGreaterThan(0);
  });

  it('interactions live steering', async () => {
    // [START interactions_live_steering]
    // Make sure to include the following import:
    // import {GoogleGenAI} from '@google/genai';
    const ai = new GoogleGenAI({apiVersion: 'v1beta'});
    const interaction = await ai.interactions.create({model: 'omni-live'});

    const session = await ai.interactions.connect(interaction.id);
    const watch = async (numVideoFrames = 5) => {
      let seen = 0;
      for await (const event of session.receive()) {
        if (event.event_type === 'step.delta' && event.delta.type === 'video') {
          if (++seen >= numVideoFrames) break;
        }
      }
      return seen;
    };

    let before = 0;
    let after = 0;
    try {
      await session.send({
        event_type: 'world_setup',
        world_prompt: 'A lighthouse on a rocky coast at dusk.',
      });
      before = await watch();

      // Steer the running world with a text prompt.
      await session.send({
        event_type: 'input',
        content: [{type: 'text', text: 'Make it start raining.'}],
      });
      after = await watch();

      await session.complete();
      for await (const event of session.receive()) {
        if (event.event_type === 'interaction.completed') break;
      }
    } finally {
      session.detach();
    }
    console.log(`Video chunks before steering: ${before}, after: ${after}`);
    // [END interactions_live_steering]
    expect(after).toBeGreaterThan(0);
  });

  it('interactions live auth tokens', async () => {
    // [START interactions_live_auth_tokens]
    // Make sure to include the following import:
    // import {GoogleGenAI} from '@google/genai';

    // Backend: create a Live Interaction and mint a short-lived auth token
    // scoped exclusively to `interaction.id`.
    const backendAi = new GoogleGenAI({apiVersion: 'v1beta'});
    const interaction = await backendAi.interactions.create({
      model: 'omni-live',
    });
    const expireTime = new Date(Date.now() + 15 * 60 * 1000).toISOString();
    const token = await backendAi.interactions.authTokens.create(
      interaction.id,
      {expire_time: expireTime},
    );
    if (!token.auth_token) {
      throw new Error('Expected an auth_token from authTokens.create().');
    }

    // Browser / untrusted client: pass `token.auth_token` (`auth_tokens/...`)
    // as `apiKey` so the raw server API key is never exposed on the client.
    const clientAi = new GoogleGenAI({
      apiKey: token.auth_token,
      apiVersion: 'v1beta',
    });
    let videoFrames = 0;
    try {
      const session = await clientAi.interactions.connect(interaction.id);
      try {
        await session.send({
          event_type: 'world_setup',
          world_prompt: 'A koi pond in a zen garden.',
        });
        for await (const event of session.receive()) {
          if (
            event.event_type === 'step.delta' &&
            event.delta.type === 'video' &&
            ++videoFrames >= 5
          ) {
            break;
          }
        }

        await session.complete();
        for await (const event of session.receive()) {
          if (event.event_type === 'interaction.completed') break;
        }
      } finally {
        session.detach();
      }
    } finally {
      // Backend: revoke the token when finished.
      await backendAi.interactions.authTokens.delete(
        interaction.id,
        token.auth_token,
      );
    }
    console.log(`Received ${videoFrames} video chunks.`);
    // [END interactions_live_auth_tokens]
    expect(videoFrames).toBeGreaterThan(0);
  });

  it('interactions live webrtc', async () => {
    // WebRTC needs browser APIs (`RTCPeerConnection`, `document`), so skip
    // this sample under Node.
    if (
      typeof document === 'undefined' ||
      typeof RTCPeerConnection === 'undefined'
    ) {
      pending('The WebRTC sample requires a browser.');
      return;
    }

    // [START interactions_live_webrtc]
    // Make sure to include the following import:
    // import {GoogleGenAI, InteractionWebRTCTransport} from '@google/genai';

    // 1. Backend: create a Live Interaction and mint a short-lived auth token.
    const backendAi = new GoogleGenAI({apiVersion: 'v1beta'});
    const interaction = await backendAi.interactions.create({
      model: 'omni-live',
    });
    const token = await backendAi.interactions.authTokens.create(
      interaction.id,
    );
    if (!token.auth_token) {
      throw new Error('Expected an auth_token from authTokens.create().');
    }

    try {
      // 2. Browser: the world's video and audio arrive as native WebRTC media
      // tracks, played by these page elements.
      const transport = new InteractionWebRTCTransport({
        videoElement: document.querySelector('video'),
        audioElement: document.querySelector('audio'),
      });

      // 3. Connect over WebRTC (`POST /v1beta/interactions/{id}:webrtc` SDP
      // exchange + `"events"` RTCDataChannel for JSON events).
      const clientAi = new GoogleGenAI({
        apiKey: token.auth_token,
        apiVersion: 'v1beta',
      });
      const session = await clientAi.interactions.connect(interaction.id, {
        transport,
      });
      try {
        await session.send({
          event_type: 'world_setup',
          world_prompt: 'A serene alpine village at sunrise.',
        });

        // Let the world play for a few seconds, then steer it.
        const sleep = (ms = 3000) =>
          new Promise((resolve) => setTimeout(resolve, ms));
        await sleep();
        await session.send({
          event_type: 'user_action',
          action: 'key_click',
          input: 'arrow_left',
        });
        await sleep();

        await session.complete();
        for await (const event of session.receive()) {
          if (event.event_type === 'interaction.completed') break;
        }
      } finally {
        session.detach();
      }
    } finally {
      // Backend: revoke the token when finished.
      await backendAi.interactions.authTokens.delete(
        interaction.id,
        token.auth_token,
      );
    }
    // [END interactions_live_webrtc]
  });
});
