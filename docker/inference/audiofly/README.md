# AudioFly inference image

[iFLYTEK AudioFly](https://modelscope.cn/models/iflytek/AudioFly) is an open source text-to-audio model from iFLYTEK. It is a latent diffusion model with 1 billion parameters that turns a text description into high-fidelity 44.1 kHz sound effects and ambient sound.

The model repository contains its own inference code (the `ldm/` package), `config/config.yaml`, the `flan-t5-large` text encoder and the `models/ldm/model.ckpt` weights. General engines such as vLLM-Omni cannot run it, so it has this dedicated image. The image has a FastAPI service with the same OpenAI-compatible Speech API as vLLM-Omni, so the ModelHub aigateway can proxy `/v1/audio/speech` to it without changes.

## How it works

1. At start-up, `entry.py` uses `csghub-sdk` to download the model repository to `/workspace/$REPO_ID`
2. `serve.sh` changes to the root of the model repository (the inference code uses relative paths) and adds it to `PYTHONPATH`
3. `server.py` loads the model, keeps it in GPU memory and serves the API on port 8000

## API endpoints

### POST /v1/audio/speech

Generates audio and returns it as `audio/wav`.

| Parameter | Type | Required | Default | Description |
|------|------|------|--------|------|
| `input` | string | Yes | - | Description of the audio (English works best), such as `Fierce winds howl through the valley` |
| `response_format` | string | No | wav | Only `wav` is supported |
| `cfg` | number | No | 3.5 | Guidance scale: how closely the audio follows the text (the authors advise against changing it) |
| `ddim_steps` | integer | No | 200 | Number of denoising steps, 1-1000 (the authors advise against changing it) |
| `model` / `voice` / `speed` | - | No | - | Accepted for compatibility and ignored; the model has no voices or speaking rate |
| `stream` | boolean | No | false | Streaming is not supported; `true` returns 400 |

```bash
curl -X POST http://127.0.0.1:8000/v1/audio/speech \
  -H "Content-Type: application/json" \
  -d '{"input": "Fierce winds howl through the valley"}' \
  --output output.wav
```

### POST /v1/audio/speech/batch

Generates several clips. `items` is an array, and each item takes the same parameters as a single request (top-level fields are the defaults for every item). It returns JSON with base64 audio in the same structure as the vLLM-Omni batch response. `usage` holds the number of input characters, which the gateway uses for metering.

```bash
curl -X POST http://127.0.0.1:8000/v1/audio/speech/batch \
  -H "Content-Type: application/json" \
  -d '{"items": [{"input": "heavy rain on a tin roof"}, {"input": "a dog barking in the distance"}]}'
```

### GET /v1/audio/voices

Returns an empty list, because the model has no preset voices. `POST`, `PUT` and `DELETE` return 405.

### GET /health

Health check. Returns `{"status": "ok"}` once the model is loaded.

## Running locally

```bash
docker run -d \
  -e ACCESS_TOKEN=xxx \
  -e REPO_ID="iflytek/AudioFly" \
  -e HF_ENDPOINT=https://hub.example.com \
  --gpus device=0 \
  -p 8000:8000 \
  ghcr.io/taylorelley/opencsghq/audiofly:1.0
```

On an AMD GPU, use the ROCm image and pass the render and video devices to the container:

```bash
docker run -d \
  -e ACCESS_TOKEN=xxx \
  -e REPO_ID="iflytek/AudioFly" \
  -e HF_ENDPOINT=https://hub.example.com \
  --device=/dev/kfd \
  --device=/dev/dri \
  --group-add video \
  --group-add render \
  -p 8000:8000 \
  ghcr.io/taylorelley/opencsghq/audiofly-rocm:1.0
```

## Notes

- NVIDIA CUDA 12.1 and AMD ROCm 7.2.2 GPUs are supported. Diffusion sampling is too heavy for a CPU. Requests are handled one at a time, so that GPU memory does not run out.
- With the default `ddim_steps=200` one generation takes from a few seconds to tens of seconds, so only non-streaming calls make sense.
- The NVIDIA and AMD engine settings are in `configs/inference/audiofly.json` and `configs/inference/amd-audiofly.json`. The runtime framework is matched by the model name `AudioFly`. The model repository needs the `text-to-audio` pipeline tag; the API still uses the platform's `/v1/audio/speech` route.
