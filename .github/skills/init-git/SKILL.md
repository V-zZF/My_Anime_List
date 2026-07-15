---
name: init-git
description: "Use when: you need to initialize a folder as a Git repository, add a basic .gitignore, and create the first commit."
---

# Initialize a Folder as a Git Repository

Use this skill when a local folder should be turned into a Git repository.

## Goal

Set up Git in the target folder, prepare a basic ignore file if needed, and create an initial commit.

## When to use

- The folder exists but has no Git history yet.
- You want to start version control for a new project.
- You need to prepare a folder before pushing it to GitHub or another remote.

## Steps

1. Confirm the target folder path.
2. Check whether the folder is already a Git repository.
3. If not, run `git init` inside the folder.
4. Create a `.gitignore` file if one is missing and include common temporary or build artifacts.
5. Review the repository status with `git status`.
6. Stage and commit the initial files with `git add .` and `git commit -m "Initial commit"`.
7. If requested, connect the repository to a remote such as GitHub.

## Decision points

- If the folder already contains `.git`, do not reinitialize it; report that it is already a Git repository.
- If the folder contains secrets, generated files, or large build output, add them to `.gitignore` before committing.
- If the user wants to push to a remote, ask for the remote URL or repository name after initialization.

## Completion checklist

- `git rev-parse --is-inside-work-tree` returns `true`.
- A `.git` directory exists in the folder.
- A `.gitignore` file exists when appropriate.
- The initial commit has been created.
- `git status` shows a clean working tree or only expected changes.

## Example prompts

- "Initialize this folder as a Git repository"
- "Set up Git in this project folder and create the first commit"
- "Turn this directory into a Git repository and add a basic .gitignore"
