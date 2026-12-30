# Fish Audio TTS API

Fish Audio is a text-to-speech (TTS) service with support for many voices and a wide range of emotions.

## API endpoint

### POST /v1/tts

Converts text to speech.

#### Request header

```
Content-Type: application/json
```

#### Request body

| Name | Type | Required | Default | Description |
|--------|------|------|--------|------|
| `text` | string | Yes | - | Text to convert to speech |
| `temperature` | number | No | 0.9 | Randomness of the speech. Higher values (such as 1.0) are more random, lower values (such as 0.1) more deterministic. 0.9 is recommended for the s1 model<br>**Range**: 0 <= x <= 1 |
| `top_p` | number | No | 0.9 | Diversity, by nucleus sampling. Lower values (such as 0.1) are more focused, higher values (such as 1.0) more diverse. 0.9 is recommended for the s1 model<br>**Range**: 0 <= x <= 1 |
| `references` | ReferenceAudio[] \| null | No | null | Reference audio for the voice, serialised with MessagePack. Overrides `reference_voices` and `reference_texts` |
| `reference_id` | string \| null | No | null | ID of the reference voice |
| `prosody` | ProsodyControl | No | - | Prosody of the speech |
| `prosody.speed` | number | No | 1 | Speaking rate |
| `prosody.volume` | number | No | 0 | Volume |
| `chunk_length` | integer | No | 200 | Chunk length<br>**Range**: 100 <= x <= 300 |
| `normalize` | boolean | No | true | Whether to normalise the speech. Lowers latency, but can make numbers and dates less accurate |
| `format` | enum<string> | No | mp3 | Audio format<br>**Options**: wav, pcm, mp3, opus |
| `sample_rate` | integer \| null | No | null | Sample rate |
| `mp3_bitrate` | enum<integer> | No | 128 | MP3 bit rate<br>**Options**: 64, 128, 192 |
| `opus_bitrate` | enum<integer> | No | 32 | Opus bit rate<br>**Options**: -1000, 24, 32, 48, 64 |
| `latency` | enum<string> | No | normal | Latency mode. `balanced` lowers latency and can lower quality<br>**Options**: normal, balanced |

#### Example request

```json
{
  "text": "Hello, this is a test.",
  "temperature": 0.9,
  "top_p": 0.9,
  "reference_id": "my-voice",
  "prosody": {
    "speed": 1.0,
    "volume": 0
  },
  "chunk_length": 200,
  "normalize": true,
  "format": "mp3",
  "mp3_bitrate": 128,
  "latency": "normal"
}
```

#### Response

On success, the audio file as binary data. The Content-Type follows the requested `format` (such as `audio/mpeg` for mp3).

## Emotion tags

Tags in the text control the emotion of the speech. The format is `(tag)`.

### Basic emotions (24)

| Emotion | Tag | Tone | Example uses |
|------|------|------|------------|
| Happy | `(happy)` | cheerful, upbeat | good news, greetings |
| Sad | `(sad)` | melancholy, downcast | sympathy, bad news |
| Angry | `(angry)` | angry, aggressive | complaints, warnings |
| Excited | `(excited)` | energetic, enthusiastic | announcements, celebrations |
| Calm | `(calm)` | calm, relaxed | instructions, meditation |
| Nervous | `(nervous)` | anxious, uncertain | disclaimers, apologies |
| Confident | `(confident)` | self-assured, firm | presentations, sales |
| Surprised | `(surprised)` | shocked, amazed | reactions, discoveries |
| Satisfied | `(satisfied)` | content, pleased | confirmations, reviews |
| Delighted | `(delighted)` | very happy, joyful | celebrations, praise |
| Scared | `(scared)` | frightened, fearful | warnings, horror stories |
| Worried | `(worried)` | concerned, troubled | worries, problems |
| Upset | `(upset)` | uneasy, distressed | complaints, problems |
| Frustrated | `(frustrated)` | annoyed, discouraged | technical problems, delays |
| Depressed | `(depressed)` | very sad, hopeless | serious subjects |
| Empathetic | `(empathetic)` | understanding, caring | support, counselling |
| Embarrassed | `(embarrassed)` | ashamed, awkward | apologies, mistakes |
| Disgusted | `(disgusted)` | disgusted, repelled | negative reviews |
| Moved | `(moved)` | touched | moving moments |
| Proud | `(proud)` | proud, satisfied | achievements, praise |
| Relaxed | `(relaxed)` | easy-going, casual | casual conversation |
| Grateful | `(grateful)` | thankful | thanks, appreciation |
| Curious | `(curious)` | curious, interested | questions, exploration |
| Sarcastic | `(sarcastic)` | sarcastic, mocking | humour, criticism |

### Advanced emotions (25)

| Emotion | Tag | Tone | Example uses |
|------|------|------|------------|
| Disdainful | `(disdainful)` | scornful | criticism, refusal |
| Unhappy | `(unhappy)` | dissatisfied | complaints, feedback |
| Anxious | `(anxious)` | very worried, restless | urgent matters |
| Hysterical | `(hysterical)` | out of control | extreme reactions |
| Indifferent | `(indifferent)` | uncaring, neutral | neutral replies |
| Uncertain | `(uncertain)` | doubtful, unsure | speculation, questions |
| Doubtful | `(doubtful)` | sceptical, questioning | disbelief, challenges |
| Confused | `(confused)` | puzzled | requests for clarification |
| Disappointed | `(disappointed)` | let down | unmet expectations |
| Regretful | `(regretful)` | sorry, remorseful | apologies, mistakes |
| Guilty | `(guilty)` | guilty, responsible | confessions, apologies |
| Ashamed | `(ashamed)` | deeply ashamed | serious mistakes |
| Jealous | `(jealous)` | jealous, resentful | comparisons |
| Envious | `(envious)` | envious, longing | admiration with longing |
| Hopeful | `(hopeful)` | hopeful about the future | plans |
| Optimistic | `(optimistic)` | positive | encouragement |
| Pessimistic | `(pessimistic)` | negative | warnings, doubt |
| Nostalgic | `(nostalgic)` | longing for the past | memories, stories |
| Lonely | `(lonely)` | lonely, isolated | emotional content |
| Bored | `(bored)` | uninterested, weary | lack of interest |
| Contemptuous | `(contemptuous)` | contemptuous | strong criticism |
| Sympathetic | `(sympathetic)` | sympathetic | condolences |
| Compassionate | `(compassionate)` | deeply caring | support, help |
| Determined | `(determined)` | resolute | goals, commitments |
| Resigned | `(resigned)` | accepting defeat | giving up, acceptance |

### Tone markers (5)

These control volume and intensity:

| Tone | Tag | Description | Use |
|------|------|------|---------|
| Hurried | `(in a hurry tone)` | rushed, urgent | time-sensitive information |
| Shouting | `(shouting)` | loud, calling out | getting attention |
| Screaming | `(screaming)` | very loud, panicked | emergencies, fear |
| Whispering | `(whispering)` | very soft, secretive | secrets, quiet scenes |
| Soft | `(soft tone)` | gentle, quiet | comfort, lullabies |

### Audio effects (10)

These add natural human sounds:

| Effect | Tag | Description | Suggested text |
|------|------|------|---------|
| Laughing | `(laughing)` | laughing | Ha, ha, ha |
| Chuckling | `(chuckling)` | chuckling | Heh, heh |
| Sobbing | `(sobbing)` | sobbing | (optional) |
| Crying Loudly | `(crying loudly)` | crying loudly | (optional) |
| Sighing | `(sighing)` | sighing | sigh |
| Groaning | `(groaning)` | groaning | ugh |
| Panting | `(panting)` | panting | huff, puff |
| Gasping | `(gasping)` | a sharp intake of breath | gasp |
| Yawning | `(yawning)` | yawning | yawn |
| Snoring | `(snoring)` | snoring | zzz |

### Special effects

Extra markers for atmosphere and context:

| Effect | Tag | Description |
|------|------|------|
| Audience Laughter | `(audience laughing)` | an audience laughing |
| Background Laughter | `(background laughter)` | laughter in the background |
| Crowd Laughter | `(crowd laughing)` | a crowd laughing |
| Short Pause | `(break)` | a short pause |
| Long Pause | `(long-break)` | a long pause |

**Note**: natural text such as "Ha,ha,ha" also produces laughter, without a tag.

### Examples

```
Text: "The weather is lovely today! (happy) Let's go to the park. (excited)"
```

```
Text: "Sorry I'm late. (nervous) There was a lot of traffic. (upset)"
```

```
Text: "This product is wonderful! (delighted) I highly recommend it. (confident)"
```

## Voices

The image contains no reference voices. To add one, put a clip and its transcript under `/workspace/references/<reference_id>/`, for example with a volume, and use that directory's name as the `reference_id`. Only use recordings of people who have agreed to it.

## Complete examples

### Example 1: basic text to speech

```bash
curl -X POST http://localhost:8000/v1/tts \
  -H "Content-Type: application/json" \
  -d '{
    "text": "Welcome to the Fish Audio text-to-speech service.",
    "reference_id": "my-voice",
    "format": "mp3"
  }'
```

### Example 2: text with emotion tags

```bash
curl -X POST http://localhost:8000/v1/tts \
  -H "Content-Type: application/json" \
  -d '{
    "text": "What a great day! (happy) Let us go and celebrate! (excited)",
    "reference_id": "my-voice",
    "temperature": 0.9,
    "top_p": 0.9,
    "format": "mp3"
  }'
```

### Example 3: speed and volume

```bash
curl -X POST http://localhost:8000/v1/tts \
  -H "Content-Type: application/json" \
  -d '{
    "text": "This text should be read slowly.",
    "reference_id": "my-voice",
    "prosody": {
      "speed": 0.8,
      "volume": 5
    },
    "format": "wav"
  }'
```

### Example 4: low latency

```bash
curl -X POST http://localhost:8000/v1/tts \
  -H "Content-Type: application/json" \
  -d '{
    "text": "This text needs a quick response.",
    "reference_id": "my-voice",
    "latency": "balanced",
    "normalize": true,
    "format": "opus",
    "opus_bitrate": 48
  }'
```

### Example 5: Python client

```python
import requests

url = "http://localhost:8000/v1/tts"

data = {
    "text": "Hello, this is an example of a call from Python. (happy)",
    "reference_id": "my-voice",
    "temperature": 0.9,
    "top_p": 0.9,
    "prosody": {
        "speed": 1.0,
        "volume": 0
    },
    "format": "mp3",
    "mp3_bitrate": 128
}

response = requests.post(url, json=data)

if response.status_code == 200:
    with open("output.mp3", "wb") as f:
        f.write(response.content)
    print("Saved the audio to output.mp3")
else:
    print(f"Error: {response.status_code} - {response.text}")
```

## Notes

1. **Temperature**: `temperature` and `top_p` control how random and diverse the speech is. The default of 0.9 usually works best.

2. **Chunk length**: `chunk_length` sets the size of the text chunks, from 100 to 300. A larger value can improve quality but adds latency.

3. **Format**:
   - `wav`: lossless, large files
   - `mp3`: lossy, small files, good for the web
   - `opus`: efficient compression, good for real-time use
   - `pcm`: raw audio

4. **Latency mode**:
   - `normal`: balances quality and latency
   - `balanced`: lower latency, possibly slightly lower quality

5. **Normalisation**: `normalize` lowers latency, but can affect how numbers and dates are pronounced.
