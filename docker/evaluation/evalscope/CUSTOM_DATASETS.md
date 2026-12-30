# Custom datasets for EvalScope

## Supported custom datasets

### civil_comments (any organisation)

Civil Comments is used to evaluate toxicity detection. **A `civil_comments` dataset from any organisation works.**

**Dataset IDs that are recognised:**
- `google/civil_comments` - the official Google version
- `abc/civil_comments` - a fork owned by the organisation ABC
- `your-org/civil_comments` - any other organisation's version
- any dataset ID that contains "civil_comments"

**Splits:**
- `train` - training set (not used for evaluation)
- `validation` - validation set (for tuning hyperparameters)
- `test` - test set (**used for the final evaluation, and the default**)

**Default behaviour:**
Evaluation uses the `test` split, which is standard practice. It holds data the model has never seen, so it shows how well the model generalises.

**Dynamic registration:**
Dataset IDs are read from the `DATASET_IDS` environment variable. Each one that contains "civil_comments" is registered with its actual dataset ID.

**Usage:**

Set `DATASET_IDS` to include a civil_comments dataset ID when you run an evaluation. It is recognised and registered automatically.

**Examples:**

```bash
# The official Google version
DATASET_IDS="google/civil_comments" \
MODEL_IDS="your-model-id" \
./start.sh

# ABC's version
DATASET_IDS="abc/civil_comments" \
MODEL_IDS="your-model-id" \
./start.sh

# Several datasets at once (only civil_comments is registered)
DATASET_IDS="abc/civil_comments,test/hellaswag" \
MODEL_IDS="your-model-id" \
./start.sh
```

## Advanced configuration

### Using a different split

To evaluate on `validation` instead of `test`, change the registration code in `custom_datasets.py`:

```python
# In register_custom_datasets()
civil_comments_meta = BenchmarkMeta(
    name='civil_comments',
    dataset_id='google/civil_comments',
    dataset_name='civil_comments',
    subset_list=['default'],
    metrics=['accuracy', 'f1'],
    few_shot_num=0,
    benchmark_cls=CivilComments,
    split='validation'  # change this line to use the validation split
)
```

**Note:** do not evaluate on `train`. The results would be misleading.

## Adding a custom dataset

To support another dataset, edit `custom_datasets.py`:

1. Create a class that inherits from `Benchmark`
2. Implement `load()` and `format_sample()`
3. Register the dataset in `register_custom_datasets()`

## Technical notes

- Custom datasets are registered before the evaluation starts
- EvalScope's own source is not changed; this is a plug-in only
- Datasets can be loaded from a local path or a remote repository
