export namespace config {
	
	export class KeyMapping {
	    physicalKey: string;
	    action: string;
	    command: string;
	
	    static createFrom(source: any = {}) {
	        return new KeyMapping(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.physicalKey = source["physicalKey"];
	        this.action = source["action"];
	        this.command = source["command"];
	    }
	}
	export class Config {
	    selectedDeviceId: string;
	    mappings: KeyMapping[];
	    minimizeToTray: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.selectedDeviceId = source["selectedDeviceId"];
	        this.mappings = this.convertValues(source["mappings"], KeyMapping);
	        this.minimizeToTray = source["minimizeToTray"];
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

export namespace input {
	
	export class DeviceInfo {
	    id: string;
	    name: string;
	    path?: string;
	
	    static createFrom(source: any = {}) {
	        return new DeviceInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.path = source["path"];
	    }
	}

}

