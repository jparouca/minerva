export namespace main {
	
	export class BookInfo {
	    title: string;
	    authors: string;
	    publisher: string;
	    language: string;
	    description: string;
	    coverPath: string;
	    identifier: string;
	
	    static createFrom(source: any = {}) {
	        return new BookInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.authors = source["authors"];
	        this.publisher = source["publisher"];
	        this.language = source["language"];
	        this.description = source["description"];
	        this.coverPath = source["coverPath"];
	        this.identifier = source["identifier"];
	    }
	}
	export class SectionInfo {
	    index: number;
	    href: string;
	    id: string;
	
	    static createFrom(source: any = {}) {
	        return new SectionInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.href = source["href"];
	        this.id = source["id"];
	    }
	}
	export class TOCItem {
	    label: string;
	    href: string;
	    children?: TOCItem[];
	
	    static createFrom(source: any = {}) {
	        return new TOCItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.href = source["href"];
	        this.children = this.convertValues(source["children"], TOCItem);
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

