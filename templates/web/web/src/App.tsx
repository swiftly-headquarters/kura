import { useState, type FormEvent } from "react"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Client } from "@/sdk"

const api = new Client()

export default function App() {
  const [name, setName] = useState("world")
  const [message, setMessage] = useState("")

  async function greet(e: FormEvent) {
    e.preventDefault()
    try {
      const res = await api.app.getHelloByName({ name })
      setMessage(res.body?.message ?? "")
    } catch (err) {
      setMessage(err instanceof Error ? err.message : String(err))
    }
  }

  return (
    <main className="flex min-h-svh items-center justify-center p-4">
      <Card className="w-full max-w-sm">
        <CardHeader>
          <CardTitle>Say hello</CardTitle>
          <CardDescription>Calls the server's GetHelloByName over gRPC-web.</CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={greet} className="flex gap-2">
            <Input aria-label="Name" value={name} onChange={(e) => setName(e.target.value)} />
            <Button type="submit">Greet</Button>
          </form>
          {message && <p className="mt-4 text-sm" role="status">{message}</p>}
        </CardContent>
      </Card>
    </main>
  )
}
