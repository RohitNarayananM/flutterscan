# Adding Flutterscan to Your Repository

This document provides detailed instructions on how to integrate the Flutterscan GitHub Action into your own repository to automate security analysis on your Flutter and Dart projects.

## Step-by-Step Integration

### 1. Create a Workflow File

In your repository, create a new YAML file at `.github/workflows/security_scan.yml` (you can choose a different name, but this is a common convention).

```yaml
name: PR Security Scan

on:
  pull_request:
    branches:
      - master # Or your default branch, e.g., 'master', 'develop'

jobs:
  security_scan:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      pull-requests: write
    steps:
      - name: Run Flutterscan Security Scan
        uses: flutterscan/flutterscan@master
```

### 2. Commit and Push

Commit the new workflow file (`.github/workflows/security_scan.yml`) to your repository.

```bash
git add .github/workflows/security_scan.yml
git commit -m "feat: Add Flutterscan security scan workflow"
git push
```

### 3. Open a Pull Request

Once the workflow file is committed, open a new pull request against the branch specified in your `on: pull_request: branches:` section (e.g., `master`).

The GitHub Action will automatically trigger, run the Flutterscan analysis, and post a comment on your pull request with the scan results.

## Understanding the Output

The GitHub Action will post a comment on your pull request. This comment will contain a summary of the findings and a detailed breakdown of each finding, including rule ID, message, file location, and code snippets.

## Advanced Configuration

### Customizing Scan Scope

You can customize the scan by providing inputs to the action:

```yaml
        with:
          input_path: './lib' # Scan only the 'lib' directory
          output_file: 'my_results.md' # Customize the output file name
```

By following these steps, you can effectively integrate Flutterscan into your development workflow and enhance the security posture of your Flutter and Dart applications.
