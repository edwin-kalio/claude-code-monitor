# JSONL Parsing Specification

## Source Location

Claude Code stores session data in:
```
~/.claude/projects/{encoded-path}/{session-uuid}.jsonl
```

### Path Encoding

| Original | Encoded |
|----------|---------|
| `/` | `-` |
| `/Users/Edwin/Projects/kalio/platform` | `-Users-Edwin-Projects-kalio-platform` |

---

## JSONL Line Structure

Each line is a complete JSON object representing one conversation turn.

### Full Schema

```json
{
  "uuid": "string",
  "parentUuid": "string | null",
  "sessionId": "string",
  "version": "string",
  "timestamp": "ISO-8601 string",
  "cwd": "string",
  "gitBranch": "string | null",
  "message": {
    "role": "user | assistant",
    "content": [
      {
        "type": "text",
        "text": "string"
      },
      {
        "type": "tool_use",
        "id": "string",
        "name": "string",
        "input": {}
      },
      {
        "type": "tool_result",
        "tool_use_id": "string",
        "content": "string | array",
        "is_error": "boolean | undefined"
      }
    ],
    "usage": {
      "input_tokens": "number",
      "output_tokens": "number",
      "cache_creation_input_tokens": "number | undefined",
      "cache_read_input_tokens": "number | undefined"
    }
  },
  "toolUseResult": {}
}
```

---

## Content Types

### Text Message

```json
{
  "type": "text",
  "text": "I'll help you implement the authentication flow..."
}
```

**Extraction:**
- Display first 100 characters as summary
- Full text available on expansion

### Tool Use

```json
{
  "type": "tool_use",
  "id": "toolu_01ABC123",
  "name": "Edit",
  "input": {
    "file_path": "/Users/Edwin/Projects/kalio/platform/src/auth.ts",
    "old_string": "const token = getToken();",
    "new_string": "const token = validateToken(getToken());"
  }
}
```

**Extraction by Tool:**

| Tool | Extract From | Summary Format |
|------|--------------|----------------|
| `Edit` | `input.file_path` | `Editing {basename}` |
| `Write` | `input.file_path` | `Writing {basename}` |
| `Read` | `input.file_path` | `Reading {basename}` |
| `Bash` | `input.command` | `$ {command[:50]}` |
| `Glob` | `input.pattern` | `Glob: {pattern}` |
| `Grep` | `input.pattern` | `Grep: {pattern}` |
| `Task` | `input.description` | `Task: {description}` |
| `WebFetch` | `input.url` | `Fetch: {domain}` |
| `WebSearch` | `input.query` | `Search: {query}` |
| `TodoWrite` | `input.todos` | `Todos: {count} items` |

### Tool Result

```json
{
  "type": "tool_result",
  "tool_use_id": "toolu_01ABC123",
  "content": "File edited successfully",
  "is_error": false
}
```

**Extraction:**
- Show content as result summary
- Highlight errors with `is_error: true`
- Content can be string or array of objects

---

## Tool Input Details

### Edit Tool

```json
{
  "file_path": "/absolute/path/to/file.ts",
  "old_string": "original code",
  "new_string": "replacement code",
  "replace_all": false
}
```

**Display:**
- Show diff with `-` for old, `+` for new
- Truncate long strings with `...`

### Bash Tool

```json
{
  "command": "bun run test",
  "description": "Run test suite",
  "timeout": 120000
}
```

**Display:**
- Show command with `$` prefix
- Include description if available

### Read Tool

```json
{
  "file_path": "/absolute/path/to/file.ts",
  "offset": 0,
  "limit": 2000
}
```

**Display:**
- Show filename
- Note if partial read (offset/limit)

### Task Tool

```json
{
  "description": "Research authentication patterns",
  "prompt": "...",
  "subagent_type": "Explore"
}
```

**Display:**
- Show description
- Indicate subagent type

---

## Token Usage

```json
{
  "usage": {
    "input_tokens": 12456,
    "output_tokens": 3421,
    "cache_creation_input_tokens": 5000,
    "cache_read_input_tokens": 8000
  }
}
```

**Aggregation:**
- Sum all `input_tokens` for session total
- Sum all `output_tokens` for session total
- Track cache separately for efficiency metrics

---

## Parsing Strategy

### Incremental Reading

1. Track file position (byte offset) per session
2. On file change notification:
   - Seek to last position
   - Read new lines only
   - Update position
3. Parse each line as JSON
4. Extract activities

### Error Handling

| Error | Action |
|-------|--------|
| Invalid JSON | Skip line, log warning |
| Missing fields | Use defaults |
| File deleted | Remove session |
| Permission denied | Skip file |

### Performance Considerations

- Use `orjson` for fast parsing
- Stream lines, don't load entire file
- Cache parsed metadata
- Debounce rapid file changes (100ms)

---

## Session Discovery

### On Startup

1. Scan `~/.claude/projects/` for directories
2. For each directory:
   - Find `.jsonl` files
   - Filter by modification time (last 24h default)
   - Parse first and last lines for metadata
3. Build session list

### Continuous Monitoring

1. Watch `~/.claude/projects/` with `watchfiles`
2. On new file: add session
3. On modified file: parse new content
4. On deleted file: remove session

---

## Example Parsing Flow

```
Input: ~/.claude/projects/-Users-Edwin-Projects-kalio-platform/abc123.jsonl

Line: {"timestamp":"2026-01-21T14:32:15.000Z","message":{"role":"assistant","content":[{"type":"tool_use","id":"t1","name":"Edit","input":{"file_path":"/Users/Edwin/Projects/kalio/platform/src/auth.ts","old_string":"x","new_string":"y"}}],"usage":{"input_tokens":100,"output_tokens":50}}}

Parsed Activity:
{
  "id": "t1",
  "session_id": "abc123",
  "timestamp": datetime(2026, 1, 21, 14, 32, 15),
  "type": "tool_use",
  "tool_name": "Edit",
  "content": "Editing auth.ts",
  "details": {
    "file_path": "/Users/Edwin/Projects/kalio/platform/src/auth.ts",
    "old_string": "x",
    "new_string": "y"
  }
}

Updated Session:
{
  "id": "abc123",
  "token_usage": {"input": +100, "output": +50},
  "tool_counts": {"Edit": +1},
  "last_activity": datetime(2026, 1, 21, 14, 32, 15)
}
```
