import ReactMarkdown from 'react-markdown'

export function MarkdownView({ content }: { content?: string | null }) {
  if (!content) {
    return <p className="text-sm text-muted">No content yet.</p>
  }
  return (
    <div className="prose-rigit space-y-3 text-sm leading-6">
      <ReactMarkdown>{content}</ReactMarkdown>
    </div>
  )
}
