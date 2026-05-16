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

}

export namespace main {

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
