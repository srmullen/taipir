---
name: task-01
description: Create task markdown file structure.
board: main
lane: done
status: complete
tags: markdown
created-at: 2026-02-16 00:38:11
created-by: Sean Mullen
assigned-to:
---

# Goals

- Develop a format for markdown tasks. 
- A database will be able to be constructed from all the markdown files so it can be queries quickly without needing to read through all the markdown. 
- There will be a command that reads through all the markdown files and constructs the database. This is to help agents find what they need without expending context and tokens. 
- The folder containing the tasks should be configurable.
- Much of the database row/columns should come from the frontmatter. Think deeply about what fields should be required here. The frontmatter of this file could be a starting point, but is not a requirement.
- Tasks need to be able to link to other tasks. Could be parent, child, or sibling relationships. How should the linking happen?
- Markdown files can be edited directly. There will be a command that indicates a task file has changed and handles updating it in the db.

