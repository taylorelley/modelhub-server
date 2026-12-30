# LightX2V video generation API guide

How to use the video generation API of the [LightX2V](https://github.com/ModelTC/LightX2V) project. The examples assume the service runs at `http://localhost:8000`.

## API endpoints

- `POST /v1/tasks/video` - submit a video generation task (JSON)
- `POST /v1/tasks/video/form` - submit a video generation task (form upload)
- `GET /v1/tasks/{task_id}/status` - get the status of a task
- `GET /v1/files/download/{file_path}` - download a generated file

## Workflow

### 1. Submit a task

#### Option 1: JSON (recommended)

**Text to video (T2V):**

```bash
POST /v1/tasks/video
Content-Type: application/json

{
  "prompt": "A white cat sitting by the beach under sunset sky",
  "negative_prompt": "blurry, low quality, static",
  "num_fragments": 1,
  "infer_steps": 4,
  "video_duration": 5,
  "seed": 42,
  "height": 480,
  "width": 832
}
```

**Image to video (I2V):**

```bash
POST /v1/tasks/video
Content-Type: application/json

{
  "prompt": "A white cat sitting by the beach under sunset sky",
  "negative_prompt": "blurry, low quality, static",
  "image_path": "/path/to/input_image.jpg",
  "num_fragments": 1,
  "infer_steps": 4,
  "video_duration": 5,
  "seed": 42,
  "height": 480,
  "width": 832
}
```

**Response:**

```json
{
  "task_id": "abc123",
  "status": "submitted",
  "message": "Task created successfully"
}
```

#### Option 2: form upload (when you need to upload an image)

```bash
POST /v1/tasks/video/form
Content-Type: multipart/form-data

Fields:
  prompt: "A white cat sitting by the beach"
  negative_prompt: "blurry, low quality"
  image_file: <binary file>  # the image, for image to video
  infer_steps: 4
  video_duration: 5
  seed: 42
  height: 480
  width: 832
```

### 2. Check the status

Poll the status with the `task_id` from step 1:

```bash
GET /v1/tasks/{task_id}/status
```

**Response:**

```json
{
  "task_id": "abc123",
  "status": "running",  # one of: submitted, running, succeed, failed
  "progress": 0.5,      # 0.0 - 1.0
  "message": "Processing..."
}
```

**Statuses:**
- `submitted` - the task is waiting to be processed
- `running` - the task is in progress
- `succeed` - the task finished
- `failed` - the task failed

### 3. Get the result

Once the status is `succeed`, get the video in one of these ways.

#### Option 1: the task result endpoint (if available)

```bash
GET /v1/tasks/{task_id}/result
```

#### Option 2: the file download endpoint

If you know the path of the generated file (usually part of the status response):

```bash
GET /v1/files/download/{file_path}
```

**Example:**

```bash
GET /v1/files/download/outputs/videos/abc123.mp4
```

**Response:** the video as an MP4 stream

## Complete examples

### Text to video (T2V)

```bash
# 1. Submit the task
curl -X POST http://localhost:8000/v1/tasks/video \
  -H "Content-Type: application/json" \
  -d '{
    "prompt": "A beautiful sunset over the ocean",
    "negative_prompt": "blurry, low quality",
    "infer_steps": 4,
    "video_duration": 5,
    "seed": 42
  }'

# Response: {"task_id": "abc123", "status": "submitted"}

# 2. Poll the status (every 10-30 seconds)
curl http://localhost:8000/v1/tasks/abc123/status

# 3. Download the result once the status is "succeed"
curl http://localhost:8000/v1/files/download/outputs/videos/abc123.mp4 \
  -o output.mp4
```

### Image to video (I2V)

```bash
# Option 1: JSON (the image is already on the server)
curl -X POST http://localhost:8000/v1/tasks/video \
  -H "Content-Type: application/json" \
  -d '{
    "prompt": "A cat walking on the beach",
    "image_path": "/path/to/input_image.jpg",
    "infer_steps": 4,
    "video_duration": 5,
    "seed": 42
  }'

# Option 2: upload the image in a form
curl -X POST http://localhost:8000/v1/tasks/video/form \
  -F "prompt=A cat walking on the beach" \
  -F "image_file=@/local/path/to/image.jpg" \
  -F "infer_steps=4" \
  -F "video_duration=5" \
  -F "seed=42"

# The remaining steps are the same as for text to video
```

## Main parameters

| Parameter | Type | Required | Description |
|------|------|------|------|
| `prompt` | string | Yes | What the video should show |
| `negative_prompt` | string | No | What the video should not show |
| `image_path` | string | For I2V | Path of the input image |
| `infer_steps` | int | No | Number of inference steps, 4 by default (distilled model) |
| `video_duration` | int | No | Length of the video in seconds, 5 by default |
| `seed` | int | No | Random seed, for reproducible results |
| `height` | int | No | Height of the video, 480 by default |
| `width` | int | No | Width of the video, 832 by default |
| `num_fragments` | int | No | Number of fragments, 1 by default |

## Notes

1. **Polling**: check the status every 10-30 seconds, not more often
2. **File path**: `file_path` is an absolute or relative path on the server
3. **Timeouts**: generation can take a long time, so set a generous timeout
4. **Errors**: when the status is `failed`, the `message` field says why
5. **Concurrency**: mind the API's limit on concurrent requests and do not submit many tasks at once

The LoRA files are downloaded from the hub at `HF_ENDPOINT`, so mirror `lightx2v/Wan2.2-Distill-Loras` there, or set `LORA_REPO_ID` to its path on your hub.

## References

- [LightX2V on GitHub](https://github.com/ModelTC/LightX2V)
- API documentation of a running service: http://localhost:8000/docs
