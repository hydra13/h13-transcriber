import {useEffect, useState} from 'react';
import './App.css';
import {GetInitialInput, ListModels, PickAudioFile} from "../wailsjs/go/main/App";
import {domain} from "../wailsjs/go/models";

function App() {
    const [source, setSource] = useState<domain.AudioSource | null>(null);
    const [models, setModels] = useState<domain.ModelInfo[]>([]);
    const [status, setStatus] = useState('Ready');

    useEffect(() => {
        GetInitialInput()
            .then((initial) => {
                if (initial) {
                    setSource(initial);
                }
            })
            .catch((error) => setStatus(String(error)));

        ListModels()
            .then(setModels)
            .catch((error) => setStatus(String(error)));
    }, []);

    async function pickAudio() {
        try {
            const picked = await PickAudioFile();
            if (picked) {
                setSource(picked);
                setStatus('Audio loaded');
            }
        } catch (error) {
            setStatus(String(error));
        }
    }

    return (
        <main className="app-shell">
            <section className="toolbar">
                <div>
                    <h1>H13Transcriber</h1>
                    <p>{source ? source.name : 'Choose an MP3 or WAV file to begin.'}</p>
                </div>
                <button className="primary-button" onClick={pickAudio}>Open audio</button>
            </section>

            <section className="workspace">
                <div className="panel">
                    <h2>Models</h2>
                    <ul>
                        {models.map((model) => (
                            <li key={model.id}>
                                <span>{model.name}</span>
                                <small>{model.downloaded ? 'Downloaded' : 'Not downloaded'}</small>
                            </li>
                        ))}
                    </ul>
                </div>
                <div className="panel">
                    <h2>Session</h2>
                    <p>{source ? `${source.name} (${source.size} bytes)` : status}</p>
                </div>
            </section>
        </main>
    )
}

export default App
