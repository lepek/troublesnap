# Troublesnap: AI-Powered Kubernetes Diagnostics via Embedding Comparison
High-level idea: Generate and compare snapshots of cluster state to diagnose and reuse past fixes

The idea is a lightweight tool that uses AI embeddings to compare Kubernetes support bundles and detect similarities with past incidents, across clusters and time.
This helps teams:

- Identify repeat issues faster
- Apply previously effective fixes with more confidence
- Reduce the time spent on troubleshooting
- And potentially automate parts of the resolution process

## Problem Statement
- Troubleshooting production and dev clusters is time-consuming and manual
- No easy way to know if a past fix applies to a current problem
- Slow feedback loops, especially across teams and environments
- Existing tools (e.g. troubleshoot.sh) generate bundles, but analysis is manual

## Proposed Solution
- A tool that parses support bundles and uses AI embeddings to detect similarity between issues
- Stores snapshots in a local or shared vector store
- Suggests past similar incidents and fixes automatically
- Optional: integrates with LLMs to propose resolutions

## Key Benefits
- Cost savings: Reduces MTTR and manual diagnosis time
- Developer velocity: Faster root cause analysis
- Reusability: Learn from past incidents
- AI Alignment: Uses OpenAI embeddings with offline support (free-tier usable)

## Security Considerations
- No PII or sensitive secrets are transmitted to external APIs unless explicitly allowed
- Option to run embedding models locally (in future iterations)
- Bundles are parsed and stored locally unless configured otherwise

## Use Cases
- Development environments
- Customer support (CUST)
- Engineering and SRE environments
- Can scale across teams to create shared intelligence

## Next Steps
- Team review + feedback
- Security review (data handling, API usage)
- Pilot in DEV
- Evaluate impact and iterate

## References
- [troubleshoot.sh support bundle](https://troubleshoot.sh/docs/support-bundle/introduction/)
- [OpenAI data usage over API](https://help.openai.com/en/articles/5722486-how-your-data-is-used-to-improve-model-performance)
- [Embeddings](https://medium.com/@eugenesh4work/what-are-embeddings-and-how-do-it-work-b35af573b59e)

## Requirements to validate PoC
- PoC: Bundle ingestion → Text extraction → Chunking → Embedding → Storage → Comparison
- Security approval to send Proteus cluster logs and config data to OpenAI models
- OpenAI credits (paid tier)

## Project Diagram
![Project Diagram](./assets/troublesnap.jpg)

## Usage

```bash
troublesnap snapshot <bundle-path> <output-name>       # Procesa y vectoriza un bundle
troublesnap compare <new-bundle> <store>  # Compara el bundle con un histórico y da scores de similitud
troublesnap fix-suggest <new-bundle> 
```

Example:

```bash
$ troublesnap snapshot ./bundle-2024-07-10
Bundle processed and stored as 'bundle-2024-07-10'

$ troublesnap compare ./bundle-2025-07-14 ./snapshot-store
Comparing to 12 previous cases...
Most similar: bundle-2024-07-10 (similarity: 0.91)

$ troublesnap fix-suggest ./bundle-2025-07-14
Likely fix: Recreate PVC with correct name
Confidence: 87%
```
