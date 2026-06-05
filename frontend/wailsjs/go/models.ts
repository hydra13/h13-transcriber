export namespace domain {

	export class AudioSource {
	    path: string;
	    name: string;
	    size: number;
	    durationMs: number;

	    static createFrom(source: any = {}) {
	        return new AudioSource(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.size = source["size"];
	        this.durationMs = source["durationMs"];
	    }
	}
	export class ModelInfo {
	    id: string;
	    name: string;
	    fileName: string;
	    url: string;
	    sizeBytes: number;
	    description: string;
	    downloaded: boolean;
	    path: string;

	    static createFrom(source: any = {}) {
	        return new ModelInfo(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.fileName = source["fileName"];
	        this.url = source["url"];
	        this.sizeBytes = source["sizeBytes"];
	        this.description = source["description"];
	        this.downloaded = source["downloaded"];
	        this.path = source["path"];
	    }
	}
	export class TranscriptSegment {
	    id: string;
	    startMs: number;
	    endMs: number;
	    text: string;
	    speaker?: string;

	    static createFrom(source: any = {}) {
	        return new TranscriptSegment(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.startMs = source["startMs"];
	        this.endMs = source["endMs"];
	        this.text = source["text"];
	        this.speaker = source["speaker"];
	    }
	}
	export class TranscriptSession {
	    id: string;
	    sourcePath: string;
	    sourceName: string;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	    modelId: string;
	    modelName: string;
	    engineId: string;
	    original: TranscriptSegment[];
	    edited: TranscriptSegment[];

	    static createFrom(source: any = {}) {
	        return new TranscriptSession(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.sourcePath = source["sourcePath"];
	        this.sourceName = source["sourceName"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	        this.modelId = source["modelId"];
	        this.modelName = source["modelName"];
	        this.engineId = source["engineId"];
	        this.original = this.convertValues(source["original"], TranscriptSegment);
	        this.edited = this.convertValues(source["edited"], TranscriptSegment);
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace main {

	export class TranscribeOptions {
	    language: string;

	    static createFrom(source: any = {}) {
	        return new TranscribeOptions(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.language = source["language"];
	    }
	}
	export class TranscriptionJob {
	    id: string;

	    static createFrom(source: any = {}) {
	        return new TranscriptionJob(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	    }
	}

}
