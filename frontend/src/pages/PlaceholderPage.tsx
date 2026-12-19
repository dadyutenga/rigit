export function PlaceholderPage({ title, body }: { title: string; body: string }) {
  return (
    <div>
      <h1>{title}</h1>
      <p className="mt-2 max-w-2xl text-sm">{body}</p>
    </div>
  )
}
