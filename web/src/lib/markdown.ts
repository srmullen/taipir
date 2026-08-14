import { marked } from 'marked'
import DOMPurify from 'dompurify'

// renderMarkdown parses md and sanitizes the result, for any read-only
// surface rendering user-authored markdown (task bodies, lane workflow
// docs) as HTML via {@html}.
export function renderMarkdown(md: string): string {
  return DOMPurify.sanitize(marked.parse(md) as string)
}
