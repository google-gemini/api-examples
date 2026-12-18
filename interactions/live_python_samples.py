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

"""High-level code samples for experimental Gemini Live Interactions in Python.

The samples use `omni-live`, an interactive world model: a `world_setup` event
describes the world, the model streams it back as video and audio
`step.delta` events, and `user_action` / `input` events steer it in real time.
"""

# pylint: disable=g-import-not-at-top,line-too-long,invalid-name,missing-class-docstring,missing-function-docstring

from absl.testing import absltest


class LivePythonSamplesTest(absltest.TestCase):

  def test_interactions_live_websocket(self):
    # [START interactions_live_websocket]
    import asyncio
    from google import genai

    async def main():
      client = genai.Client(http_options={"api_version": "v1beta"})

      # 1. Create a Live Interaction on the server.
      interaction = await client.aio.interactions.create(model="omni-live")

      # 2. Connect over a bidirectional WebSocket session and describe the
      # world to simulate.
      frames = {"video": 0, "audio": 0}
      async with client.aio.interactions.connect(interaction.id) as session:
        await session.send({
            "event_type": "world_setup",
            "world_prompt": "A serene alpine village at sunrise.",
        })

        # 3. The world streams back as base64 video (JPEG) and audio (PCM)
        # chunks. Steer it with keyboard actions while it plays.
        keys = ["arrow_up", "arrow_left", "arrow_right"]
        async for event in session.receive():
          if event.event_type == "step.delta" and event.delta.type in frames:
            frames[event.delta.type] += 1
            if event.delta.type == "video" and frames["video"] % 5 == 0:
              if not keys:
                break
              await session.send({
                  "event_type": "user_action",
                  "action": "key_click",
                  "input": keys.pop(0),
              })

        # 4. Complete the interaction on the server and drain final usage.
        await session.complete()
        async for event in session.receive():
          if event.event_type == "interaction.completed":
            if event.usage and event.usage.total_tokens is not None:
              print(f"Total tokens: {event.usage.total_tokens}")
            break
      print(
          f"Received {frames['video']} video and {frames['audio']} audio"
          " chunks."
      )
      return frames

    frames = asyncio.run(main())
    # [END interactions_live_websocket]
    self.assertGreater(frames["video"], 0)

  def test_interactions_live_steering(self):
    # [START interactions_live_steering]
    import asyncio
    from google import genai

    async def main():
      client = genai.Client(http_options={"api_version": "v1beta"})
      interaction = await client.aio.interactions.create(model="omni-live")

      async def watch(session, num_video_frames):
        seen = 0
        async for event in session.receive():
          if event.event_type == "step.delta" and event.delta.type == "video":
            seen += 1
            if seen >= num_video_frames:
              break
        return seen

      async with client.aio.interactions.connect(interaction.id) as session:
        await session.send({
            "event_type": "world_setup",
            "world_prompt": "A lighthouse on a rocky coast at dusk.",
        })
        before = await watch(session, 5)

        # Steer the running world with a text prompt.
        await session.send({
            "event_type": "input",
            "content": [{"type": "text", "text": "Make it start raining."}],
        })
        after = await watch(session, 5)

        await session.complete()
        async for event in session.receive():
          if event.event_type == "interaction.completed":
            break
      print(f"Video chunks before steering: {before}, after: {after}")
      return after

    after = asyncio.run(main())
    # [END interactions_live_steering]
    self.assertGreater(after, 0)

  def test_interactions_live_auth_tokens(self):
    # [START interactions_live_auth_tokens]
    import asyncio
    import datetime
    from google import genai

    async def main():
      # Backend: create a Live Interaction and mint a short-lived auth token
      # scoped exclusively to `interaction.id`.
      backend_client = genai.Client(http_options={"api_version": "v1beta"})
      interaction = await backend_client.aio.interactions.create(
          model="omni-live"
      )
      expire_time = datetime.datetime.now(
          datetime.timezone.utc
      ) + datetime.timedelta(minutes=15)
      token = await backend_client.aio.interactions.auth_tokens.create(
          interaction.id,
          expire_time=expire_time,
      )
      if not token.auth_token:
        raise RuntimeError("Expected an auth_token from auth_tokens.create().")

      # Untrusted client: authenticate using only the `auth_tokens/...` secret.
      edge_client = genai.Client(
          api_key=token.auth_token,
          http_options={"api_version": "v1beta"},
      )
      video_frames = 0
      try:
        async with edge_client.aio.interactions.connect(
            interaction.id
        ) as session:
          await session.send({
              "event_type": "world_setup",
              "world_prompt": "A koi pond in a zen garden.",
          })
          async for event in session.receive():
            if event.event_type == "step.delta" and event.delta.type == "video":
              video_frames += 1
              if video_frames >= 5:
                break

          await session.complete()
          async for event in session.receive():
            if event.event_type == "interaction.completed":
              break
      finally:
        # Backend: revoke the token when finished.
        await backend_client.aio.interactions.auth_tokens.delete(
            interaction.id,
            token.auth_token,
        )
      print(f"Received {video_frames} video chunks.")
      return video_frames

    video_frames = asyncio.run(main())
    # [END interactions_live_auth_tokens]
    self.assertGreater(video_frames, 0)


if __name__ == "__main__":
  absltest.main()
