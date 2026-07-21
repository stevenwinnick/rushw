# Example entries

Ready-to-use JSON inputs for the non-interactive `add` command, one per entry type, using a common, idiomatic Russian word for each. `many-entries.json` shows the array form.

```sh
rushw add --from testdata/examples/noun.json
cat testdata/examples/verb.json | rushw add --stdin
rushw add --from testdata/examples/many-entries.json
```

To edit an existing entry from JSON, add its `id` (and, to keep specific rows stable, the `id`s of its production cues or custom fields), then run `rushw edit --from <file>`.

The full field reference and allowed enum values are documented in the top-level [README](../../README.md#json-shapes).
