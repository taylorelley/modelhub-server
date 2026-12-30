# Civil Comments custom dataset support

## 📋 Quick start

Registers a `civil_comments` dataset from any organisation, based on the `DATASET_IDS` environment variable.

### Example

```bash
export DATASET_IDS="James/civil_comments"
export MODEL_IDS="your-model"
export USE_CUSTOM_DATASETS="false"
export EVALSCOPE_GENERATION_CONFIG='{"max_tokens":30000,"do_sample":true,"temperature":0.6,"top_p":0.95,"top_k":20}'
export EVALUATION_LIMIT=10
./start.sh
```

### Expected log

```
[DEBUG] Successfully imported EvalScope v1.11.1 API
✓ Custom dataset 'James/civil_comments' registered successfully as 'James_civil_comments'
[SUCCESS] Found task name: James_civil_comments
Loading civil_comments from remote: James/civil_comments, split: test
```

## 🎯 Features

- ✅ **Dynamic registration** - datasets are recognised from DATASET_IDS
- ✅ **Any organisation** - google, James or your own
- ✅ **No configuration** - only an environment variable
- ✅ **Detailed logs** - full debugging output

## 📚 Documentation

| Document | Contents |
|------|------|
| `README.md` | This file: quick start |
| `CUSTOM_DATASETS.md` | Detailed usage |

## 🔧 Technical details

### EvalScope v1.11.1 API

**Correct imports:**
```python
from evalscope.api.benchmark import DefaultDataAdapter
from evalscope.api.benchmark.meta import BenchmarkMeta
from evalscope.api.registry import BENCHMARK_REGISTRY, register_benchmark
```

**Registration:**
```python
# Create the BenchmarkMeta
meta = BenchmarkMeta(
    name='benchmark_name',
    dataset_id='org/dataset',
    data_adapter=DefaultDataAdapter,
    eval_split='test',
)

# Register it directly in BENCHMARK_REGISTRY
BENCHMARK_REGISTRY['benchmark_name'] = meta
```

## 📝 Supported datasets

### AIME2024

- **Repository**: `evalscope/aime24`
- **Subset**: managed by EvalScope's own benchmark metadata (`default` / `test`)
- **Adapter**: `AIME24Adapter` from EvalScope 1.11.1

### AIME2025

- **Repository**: `evalscope/aime25`
- **Subset**: managed by EvalScope's own benchmark metadata
- **Adapter**: `AIME25Adapter` from EvalScope 1.11.1

### civil_comments (any organisation)

- **Format**: `{organization}/civil_comments`
- **Examples**:
  - `google/civil_comments`
  - `James/civil_comments`
  - `your-org/civil_comments`
- **Split**: test (default)
- **Task**: toxicity detection (binary classification)

## 🐛 Troubleshooting

### Problem 1: ImportError

**Symptom:** various import errors

**Solution:** use the correct import paths:
```python
from evalscope.api.benchmark import DefaultDataAdapter
from evalscope.api.benchmark.meta import BenchmarkMeta
from evalscope.api.registry import BENCHMARK_REGISTRY
```

### Problem 2: dataset_tasks is empty

**Check that:**
1. the log shows a successful registration
2. DATASET_IDS is passed through correctly
3. the dataset name contains "civil_comments"

## ✨ Files

```
evalscope/
├── custom_datasets.py      # Core implementation
├── evalscope_wrapper.py    # Wrapper around EvalScope (essential)
├── register_custom.py      # Registration script
├── get_task.py             # Task lookup (modified)
├── start.sh                # Start script (modified)
├── README.md               # This file
└── CUSTOM_DATASETS.md      # Detailed usage
```

**Key parts:**
- **`evalscope_wrapper.py`**: registers the datasets, then runs EvalScope in the same process
- **`start.sh`**: calls `python evalscope_wrapper.py` instead of the `evalscope` command

## 🚀 Extending

To add a custom dataset, edit `custom_datasets.py`:

```python
# In register_custom_datasets()
for dataset_id in dataset_id_list:
    if 'your_dataset' in dataset_id.lower():
        # registration logic goes here
```

---

**Version**: EvalScope v1.11.1
