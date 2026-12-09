# Keyhole - Survey Your Mongo Land

Keyhole is a tool to explore MongoDB deployments. Instructions are available at

[![Survey Your Mongo Land with Keyhole and Maobi](https://img.youtube.com/vi/kObLsYJAruI/0.jpg)](https://youtu.be/kObLsYJAruI?si=Tv2Qbd2vHATt0WH1).

For MongoDB JSON logs parsing, use the improved [Hatchet](https://github.com/simagix/hatchet) project.

## Usage

### Reviewing and redacting sensitive data in output files

Keyhole output files (`-stats.bson.gz`, `-index.bson.gz`, `-log.bson.gz`) are in BSON format. To review what data leaves your cluster and replace or redact sensitive values before sharing:

```bash
# 1. Convert a .bson.gz output file to an editable Extended JSON file
#    (pretty-printed documents separated by `---` lines)
keyhole --bson2json out/<hostname>-stats.bson.gz
# => json data written to out/<hostname>-stats.json

# 2. Edit the .json file with any editor to replace or redact sensitive values
#    (names, emails, IP addresses, etc.)

# 3. Convert the edited file back to a .bson.gz file maobi can visualize,
#    optionally generating an HTML report in the same step
keyhole --json2bson out/<hostname>-stats.json
# => bson data written to out/<hostname>-stats.bson.gz

keyhole --json2bson out/<hostname>-stats.json --maobi https://maobi-url
# => bson file written and HTML report generated
```

### Generating a local HTML report

`--report` generates a self-contained HTML report (summary cards, replica set members, shards, databases, collections, chunk distribution, sample and raw documents) from a `.bson.gz` output file or an edited `.json` file. No server is required:

```bash
keyhole --report out/<hostname>-stats.bson.gz
# => HTML report written to out/<hostname>-stats.html

# report from redacted data
keyhole --bson2json out/<hostname>-stats.bson.gz
# edit out/<hostname>-stats.json, then:
keyhole --report out/<hostname>-stats.json
```

## License

[Apache-2.0 License](LICENSE)

## Disclaimer

This software is not supported by MongoDB, Inc. under any of their commercial support subscriptions or otherwise. Any usage of keyhole is at your own risk.

## Changes
### v1.3.x
- `-allinfo` supports high number of collections
- `-loginfo` includes raw logs

### v1.2.1
- Supports ReadPreferenceTagSets

### v1.2
- Prints connected client information from all `mongod` processes
- Prints client information from a log file
- Compares two clusters using internal metadata
- Performs deep comparison of two clusters
