import {Download, FileAudio, HardDriveDownload, Library, Settings2} from 'lucide-react'
import {useEffect, useMemo, useState} from 'react'

import {GetInitialInput, ListModels, PickAudioFile} from '../wailsjs/go/main/App'
import {Button} from './components/ui/button'
import {Progress} from './components/ui/progress'
import {formatTimestamp} from './lib/format'
import type {AudioSource, ModelInfo} from './types'

function App() {
    const [source, setSource] = useState<AudioSource | null>(null)
    const [models, setModels] = useState<ModelInfo[]>([])
    const [status, setStatus] = useState('Ready')

    const downloadedCount = useMemo(
        () => models.filter((model) => model.downloaded).length,
        [models],
    )

    const modelProgress = models.length > 0 ? downloadedCount / models.length : 0

    useEffect(() => {
        GetInitialInput()
            .then((initial) => {
                if (initial) {
                    setSource(initial)
                }
            })
            .catch((error) => setStatus(String(error)))

        ListModels()
            .then(setModels)
            .catch((error) => setStatus(String(error)))
    }, [])

    async function pickAudio() {
        try {
            const picked = await PickAudioFile()
            if (picked) {
                setSource(picked)
                setStatus('Audio loaded')
            }
        } catch (error) {
            setStatus(String(error))
        }
    }

    return (
        <main className="min-h-screen bg-zinc-100 px-8 py-6 text-zinc-950">
            <section className="mx-auto grid max-w-6xl gap-5">
                <header className="flex items-center justify-between gap-6 border-b border-zinc-300 pb-4">
                    <div className="min-w-0">
                        <p className="text-xs font-semibold uppercase tracking-wide text-sky-700">H13Transcriber</p>
                        <h1 className="mt-1 text-2xl font-semibold text-zinc-950">Transcription workspace</h1>
                    </div>
                    <div className="flex items-center gap-2">
                        <Button type="button" onClick={pickAudio}>
                            <FileAudio className="size-4" aria-hidden="true" />
                            Open audio
                        </Button>
                        <Button type="button" disabled>
                            <Download className="size-4" aria-hidden="true" />
                            Export
                        </Button>
                    </div>
                </header>

                <div className="grid grid-cols-[320px_minmax(0,1fr)] gap-5">
                    <aside className="grid content-start gap-4">
                        <section className="rounded-lg border border-zinc-300 bg-white p-4 shadow-sm">
                            <div className="mb-3 flex items-center justify-between gap-3">
                                <h2 className="text-sm font-semibold text-zinc-900">Models</h2>
                                <Library className="size-4 text-zinc-500" aria-hidden="true" />
                            </div>
                            <Progress label="Local catalog" value={modelProgress} />
                            <div className="mt-4 grid gap-2">
                                {models.slice(0, 4).map((model) => (
                                    <div
                                        className="flex items-center justify-between gap-3 border-t border-zinc-200 pt-2 text-sm"
                                        key={model.id}
                                    >
                                        <span className="truncate font-medium text-zinc-800">{model.name}</span>
                                        <span className={model.downloaded ? 'text-emerald-700' : 'text-zinc-500'}>
                                            {model.downloaded ? 'Ready' : 'Remote'}
                                        </span>
                                    </div>
                                ))}
                                {models.length === 0 && (
                                    <p className="border-t border-zinc-200 pt-3 text-sm text-zinc-500">
                                        Catalog loading.
                                    </p>
                                )}
                            </div>
                        </section>

                        <section className="rounded-lg border border-zinc-300 bg-white p-4 shadow-sm">
                            <div className="mb-3 flex items-center justify-between gap-3">
                                <h2 className="text-sm font-semibold text-zinc-900">Status</h2>
                                <Settings2 className="size-4 text-zinc-500" aria-hidden="true" />
                            </div>
                            <p className="text-sm text-zinc-600">{status}</p>
                        </section>
                    </aside>

                    <section className="min-h-[520px] rounded-lg border border-zinc-300 bg-white p-5 shadow-sm">
                        <div className="flex items-start justify-between gap-4 border-b border-zinc-200 pb-4">
                            <div className="min-w-0">
                                <h2 className="text-base font-semibold text-zinc-950">
                                    {source ? source.name : 'No audio selected'}
                                </h2>
                                <p className="mt-1 text-sm text-zinc-500">
                                    {source
                                        ? `${formatTimestamp(source.durationMs)} · ${source.size.toLocaleString()} bytes`
                                        : 'Awaiting audio source.'}
                                </p>
                            </div>
                            <HardDriveDownload className="size-5 shrink-0 text-zinc-500" aria-hidden="true" />
                        </div>

                        <div className="grid min-h-[420px] place-items-center">
                            <div className="max-w-sm text-center">
                                <p className="text-sm font-medium text-zinc-800">Transcript panel</p>
                                <p className="mt-2 text-sm leading-6 text-zinc-500">
                                    No transcript loaded.
                                </p>
                            </div>
                        </div>
                    </section>
                </div>
            </section>
        </main>
    )
}

export default App
