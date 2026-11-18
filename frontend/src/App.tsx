import { useEffect, useState, useRef } from "react"
import CodeMirror from "@uiw/react-codemirror"
import { markdown } from "@codemirror/lang-markdown"
import ReactMarkdown from "react-markdown"
import remarkGfm from "remark-gfm"
import mermaid from "mermaid"

const API = "/api/v1"

type BookmarkMeta = { id: string; title: string; source_url: string }
type Chunk = { id: string; order: number; content: string; questions?: { id: string; prompt: string }[] }

function useBookmarks() {
  const [list, setList] = useState<BookmarkMeta[]>([])
  const refresh = async () => {
    const r = await fetch(`${API}/bookmarks`)
    const j = await r.json()
    setList(j.data ?? [])
  }
  useEffect(() => { refresh() }, [])
  return { list, refresh }
}

function MermaidBlock({ code }: { code: string }) {
  const ref = useRef<HTMLDivElement>(null)
  useEffect(() => {
    mermaid.initialize({ startOnLoad: false, theme: "neutral" })
    if (ref.current) {
      const id = `m-${Math.random().toString(36).slice(2)}`
      mermaid.render(id, code).then(({ svg }) => {
        if (ref.current) ref.current.innerHTML = svg
      }).catch(() => {
        if (ref.current) ref.current.textContent = code
      })
    }
  }, [code])
  return <div ref={ref} className="my-2" />
}

export default function App() {
  const { list, refresh } = useBookmarks()
  const [url, setUrl] = useState("")
  const [creating, setCreating] = useState(false)
  const [selected, setSelected] = useState<string | null>(null)
  const [chunks, setChunks] = useState<Chunk[]>([])
  const [activeIdx, setActiveIdx] = useState(0)
  const [typed, setTyped] = useState("")
  const [wpm, setWpm] = useState(0)
  const [acc, setAcc] = useState(100)
  const [focused, setFocused] = useState(false)
  const startRef = useRef<number | null>(null)
  const [agentLog, setAgentLog] = useState<string[]>([])
  const [answer, setAnswer] = useState("")
  const [sessionsOpen, setSessionsOpen] = useState(true)
  const [agentOpen, setAgentOpen] = useState(true)

  const loadChunks = async (id: string) => {
    setSelected(id)
    const r = await fetch(`${API}/bookmarks/${id}/chunks`)
    const j = await r.json()
    setChunks(j.chunks ?? [])
    setActiveIdx(0)
    setTyped("")
    setAgentLog([])
    startRef.current = null
    setWpm(0); setAcc(100)
  }

  const create = async () => {
    if (!url) return
    setCreating(true)
    try {
      const r = await fetch(`${API}/bookmarks`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ url }) })
      const j = await r.json()
      if (!r.ok) setAgentLog(a => [...a, `Error: ${j.message ?? j.code}`])
      else {
        await refresh()
        if (j.id) loadChunks(j.id)
      }
    } finally { setCreating(false) }
  }

  const chunk = chunks[activeIdx]
  // 30s checkpoint per ticket 11
  useEffect(() => {
    if (!chunk || !typed) return
    const iid = setInterval(() => {
      fetch(`${API}/chunks/${chunk.id}/typing-sessions`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ wpm, accuracy: acc }) }).catch(() => {})
    }, 30000)
    return () => clearInterval(iid)
  }, [chunk?.id, wpm, acc, typed])

  const onType = (val: string) => {
    if (startRef.current == null) startRef.current = Date.now()
    setTyped(val)
    if (!focused) setFocused(true)
    const correct = [...val].filter((c, i) => chunk && c === chunk.content[i]).length
    const accuracy = val.length ? (correct / val.length) * 100 : 100
    setAcc(Math.round(accuracy))
    const mins = (Date.now() - (startRef.current ?? Date.now())) / 60000
    const words = val.length / 5
    setWpm(mins > 0 ? Math.round(words / mins) : 0)
    if (val.length >= (chunk?.content.length ?? 0) && chunk) {
      fetch(`${API}/chunks/${chunk.id}/typing-sessions`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ wpm: Math.round(words / mins), accuracy }) }).catch(() => {})
      setAgentLog(a => [...a, `Chunk ${chunk.order} typed — teach turn ready (${chunk.questions?.length ?? 0} questions)`])
    }
  }

  const submitAnswer = async () => {
    if (!chunk || !answer.trim()) return
    const qid = chunk.questions?.[0]?.id ?? "q1"
    const r = await fetch(`${API}/chunks/${chunk.id}/answers`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ question_id: qid, answer_text: answer }) })
    const j = await r.json()
    setAgentLog(a => [...a, `You: ${answer}`, `Mentor: ${j.feedback}`])
    setAnswer("")
  }

  return (
    <div className="h-screen flex flex-col bg-zinc-50 text-zinc-900">
      <header className="h-10 border-b bg-white flex items-center px-3 gap-2 shrink-0">
        <span className="font-semibold tracking-tight">Kaiboard</span>
        <span className="text-xs text-zinc-500">learn through typing · vibe mentoring</span>
        <span className="ml-auto text-xs text-zinc-500">Focused: {focused ? "on (Esc to exit)" : "off"} · WPM {wpm} · {acc}%</span>
      </header>

      <div className="flex flex-1 min-h-0">
        {sessionsOpen && (
          <aside className="w-[240px] border-r bg-white flex flex-col shrink-0">
            <div className="p-2 border-b flex gap-1">
              <input value={url} onChange={e => setUrl(e.target.value)} placeholder="Paste URL → Enter" className="flex-1 text-xs border rounded px-2 py-1" onKeyDown={e => e.key === 'Enter' && create()} />
              <button onClick={create} disabled={creating} className="text-xs bg-zinc-900 text-white rounded px-2 disabled:opacity-50">{creating ? "…" : "Add"}</button>
            </div>
            <div className="flex-1 overflow-auto p-1 space-y-1">
              {list.length === 0 && <div className="text-xs text-zinc-500 p-2">No bookmarks yet. Paste a URL above.</div>}
              {list.map(b => (
                <button key={b.id} onClick={() => loadChunks(b.id)} className={`w-full text-left text-xs p-2 rounded border ${selected === b.id ? "bg-zinc-900 text-white" : "bg-white hover:bg-zinc-50"}`}>
                  <div className="font-medium truncate">{b.title || b.id}</div>
                  <div className="truncate opacity-60">{b.source_url}</div>
                </button>
              ))}
            </div>
            <button onClick={() => setSessionsOpen(false)} className="text-xs p-1 border-t">◀ collapse</button>
          </aside>
        )}
        {!sessionsOpen && <button onClick={() => setSessionsOpen(true)} className="w-8 border-r bg-white text-xs">▶</button>}

        <div className="flex-1 flex min-w-0">
          <div className={`flex-1 flex flex-col min-w-0 border-r bg-white ${focused ? "flex-[2]" : ""}`}>
            <div className="h-7 border-b flex items-center px-2 gap-2 text-xs">
              <span className="font-medium">Write — CodeMirror 6</span>
              {chunk && <span className="text-zinc-500">Chunk {chunk.order}/{chunks.length} · {chunk.content.length} chars</span>}
              <span className="ml-auto flex gap-1">
                {chunks.map((_, i) => <button key={i} onClick={() => { setActiveIdx(i); setTyped(""); startRef.current = null; setWpm(0); setAcc(100) }} className={`px-1.5 py-0.5 rounded ${i === activeIdx ? "bg-zinc-900 text-white" : "bg-zinc-100"}`}>{i+1}</button>)}
              </span>
              <button onClick={() => setFocused(v => !v)} className="ml-2 border rounded px-1">{focused ? "Exit focused (Esc)" : "Focused"}</button>
            </div>
            {!chunk ? (
              <div className="flex-1 grid place-items-center text-sm text-zinc-500 p-6 text-center">Select a bookmark from Sessions.<br/>Scraped via Colly+go-defuddle → GFM chunks on FS.</div>
            ) : (
              <>
                <div className="flex-1 min-h-0 overflow-auto" onKeyDown={e => e.key === 'Escape' && setFocused(false)}>
                  <CodeMirror
                    value={typed}
                    height="100%"
                    extensions={[markdown()]}
                    placeholder={chunk.content.slice(0, 160) + " … — start typing here (per-char WPM/accuracy tracked)"}
                    onChange={onType}
                    theme="light"
                    basicSetup={{ lineNumbers: false, foldGutter: false, highlightActiveLine: false }}
                  />
                </div>
                <div className="h-6 border-t flex items-center px-2 text-xs gap-3 shrink-0">
                  <span>WPM {wpm}</span><span>Accuracy {acc}%</span><span>{typed.length}/{chunk.content.length}</span>
                </div>
                <div className="border-t bg-zinc-50 p-2 space-y-1">
                  <div className="text-xs font-medium">Teach Turn — {chunk.questions?.length ?? 0} questions</div>
                  {(chunk.questions ?? []).map(q => <div key={q.id} className="text-xs bg-white border rounded p-2"><span className="font-medium">{q.prompt}</span></div>)}
                  <div className="flex gap-1">
                    <input value={answer} onChange={e => setAnswer(e.target.value)} placeholder="Answer in your own words…" className="flex-1 text-xs border rounded px-2 py-1" />
                    <button onClick={submitAnswer} className="text-xs bg-zinc-900 text-white rounded px-2">Submit</button>
                    <button onClick={async () => {
                      const r = await fetch(`${API}/chunks/${chunk.id}/reveal`, { method: "POST" }); const j = await r.json(); setAgentLog(a => [...a, `Reveal: ${j.feedback}`])
                    }} className="text-xs border rounded px-2">Reveal</button>
                  </div>
                </div>
              </>
            )}
          </div>

          <div className={`${focused ? "w-0 overflow-hidden" : "flex-1"} flex flex-col min-w-0 bg-white`}>
            <div className="h-7 border-b flex items-center px-2 text-xs font-medium">Preview <span className="ml-2 text-zinc-500">live GFM+Mermaid</span></div>
            <div className="flex-1 overflow-auto p-4 prose prose-sm max-w-none prose-pre:bg-zinc-50">
              {!chunk ? <div className="text-zinc-500 text-sm">Preview of selected chunk will appear here (GFM tables, code blocks, Mermaid preserved per `Content format` decision).</div> :
                <ReactMarkdown
                  remarkPlugins={[remarkGfm]}
                  components={{
                    code({node, className, children, ...props}: any) {
                      const lang = /language-(\w+)/.exec(className ?? "")?.[1]
                      const code = String(children).trim()
                      if (lang === "mermaid") return <MermaidBlock code={code} />
                      return <code className={className} {...props}>{children}</code>
                    }
                  }}
                >
                  {chunk.content}
                </ReactMarkdown>
              }
            </div>
            {chunk && <div className="p-2 border-t bg-zinc-50 text-xs">Go deeper · <span className="text-zinc-500">async Tavily search (ticket 13) — stubbed for tracer</span></div>}
          </div>
        </div>

        {agentOpen && (
          <aside className="w-[360px] border-l bg-white flex flex-col shrink-0">
            <div className="h-7 border-b flex items-center px-2 text-xs font-medium">Agent <span className="ml-auto text-zinc-500">vibe mentoring (hint→reveal)</span></div>
            <div className="flex-1 overflow-auto p-2 space-y-1 text-xs">
              {agentLog.length === 0 && <div className="text-zinc-500">Mentor thread mirrors the teach turn footer. Ask why / challenge any feedback.</div>}
              {agentLog.map((l, i) => <div key={i} className="border rounded p-1.5 bg-zinc-50 whitespace-pre-wrap">{l}</div>)}
            </div>
            <div className="p-2 border-t flex gap-1">
              <input value={answer} onChange={e => setAnswer(e.target.value)} placeholder="Ask about this…" className="flex-1 text-xs border rounded px-2 py-1" />
              <button onClick={submitAnswer} className="text-xs bg-zinc-900 text-white rounded px-2">Send</button>
              <button onClick={() => setAgentOpen(false)} className="text-xs border rounded px-1">▶</button>
            </div>
          </aside>
        )}
        {!agentOpen && <button onClick={() => setAgentOpen(true)} className="w-8 border-l bg-white text-xs">◀</button>}
      </div>
    </div>
  )
}
