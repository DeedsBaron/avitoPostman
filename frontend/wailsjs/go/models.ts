export namespace dto {
	
	export class UpdateBus {
	    JsonSchema?: string;
	    Env?: string;
	    IsConsuming?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new UpdateBus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.JsonSchema = source["JsonSchema"];
	        this.Env = source["Env"];
	        this.IsConsuming = source["IsConsuming"];
	    }
	}
	export class UpdateRepository {
	    JsonSchema?: string;
	    FieldInfo: {[key: string]: models.FieldInfo};
	    MethodName?: string;
	    MethodType?: string;
	    Url?: models.Url;
	    Headers: models.Header[];
	    Env?: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateRepository(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.JsonSchema = source["JsonSchema"];
	        this.FieldInfo = this.convertValues(source["FieldInfo"], models.FieldInfo, true);
	        this.MethodName = source["MethodName"];
	        this.MethodType = source["MethodType"];
	        this.Url = this.convertValues(source["Url"], models.Url);
	        this.Headers = this.convertValues(source["Headers"], models.Header);
	        this.Env = source["Env"];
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

export namespace models {
	
	export class AppTomlInfo {
	    DatabusUrl: string;
	    AppName: string;
	
	    static createFrom(source: any = {}) {
	        return new AppTomlInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.DatabusUrl = source["DatabusUrl"];
	        this.AppName = source["AppName"];
	    }
	}
	export class GetBriefSchemaInfo {
	    ServiceName: string;
	    Owner: boolean;
	
	    static createFrom(source: any = {}) {
	        return new GetBriefSchemaInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ServiceName = source["ServiceName"];
	        this.Owner = source["Owner"];
	    }
	}
	export class BusAdditionalInfo {
	    Owner?: GetBriefSchemaInfo;
	    Producers: GetBriefSchemaInfo[];
	    Consumers: GetBriefSchemaInfo[];
	    Schema: string;
	
	    static createFrom(source: any = {}) {
	        return new BusAdditionalInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Owner = this.convertValues(source["Owner"], GetBriefSchemaInfo);
	        this.Producers = this.convertValues(source["Producers"], GetBriefSchemaInfo);
	        this.Consumers = this.convertValues(source["Consumers"], GetBriefSchemaInfo);
	        this.Schema = source["Schema"];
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
	export class BusInfo {
	    BusType: string;
	    TopicName: string;
	    Description?: string;
	    IsFavourite: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BusInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.BusType = source["BusType"];
	        this.TopicName = source["TopicName"];
	        this.Description = source["Description"];
	        this.IsFavourite = source["IsFavourite"];
	    }
	}
	export class ConsumeInfo {
	    BusType: string;
	    Url: string;
	    TopicName: string;
	    Route: string;
	    Offset: string;
	    Limit: number;
	    Threads: number;
	    ClientID: string;
	
	    static createFrom(source: any = {}) {
	        return new ConsumeInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.BusType = source["BusType"];
	        this.Url = source["Url"];
	        this.TopicName = source["TopicName"];
	        this.Route = source["Route"];
	        this.Offset = source["Offset"];
	        this.Limit = source["Limit"];
	        this.Threads = source["Threads"];
	        this.ClientID = source["ClientID"];
	    }
	}
	export class DeployedReleaseInfo {
	    Name: string;
	
	    static createFrom(source: any = {}) {
	        return new DeployedReleaseInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Name = source["Name"];
	    }
	}
	export class FavouriteBusInfo {
	    BusType: string;
	    TopicName: string;
	    Description?: string;
	    Owner?: string;
	    Producers: string[];
	    Consumers: string[];
	    Schema: string;
	    IsConsuming: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FavouriteBusInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.BusType = source["BusType"];
	        this.TopicName = source["TopicName"];
	        this.Description = source["Description"];
	        this.Owner = source["Owner"];
	        this.Producers = source["Producers"];
	        this.Consumers = source["Consumers"];
	        this.Schema = source["Schema"];
	        this.IsConsuming = source["IsConsuming"];
	    }
	}
	export class FieldInfo {
	    suggest_values: any;
	
	    static createFrom(source: any = {}) {
	        return new FieldInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.suggest_values = source["suggest_values"];
	    }
	}
	
	export class Header {
	    name: string;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new Header(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.value = source["value"];
	    }
	}
	export class History {
	    ID: number;
	    ServiceName: string;
	    MethodName: string;
	    JsonSchema: string;
	    FieldsInfo: {[key: string]: FieldInfo};
	    Headers: Header[];
	    MethodType: string;
	    IsApico: boolean;
	    Url: string;
	    Env: string;
	    StatusCode: number;
	    ResponseJsonShema: string;
	    ResponseTime: number;
	    CreatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new History(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.ServiceName = source["ServiceName"];
	        this.MethodName = source["MethodName"];
	        this.JsonSchema = source["JsonSchema"];
	        this.FieldsInfo = this.convertValues(source["FieldsInfo"], FieldInfo, true);
	        this.Headers = this.convertValues(source["Headers"], Header);
	        this.MethodType = source["MethodType"];
	        this.IsApico = source["IsApico"];
	        this.Url = source["Url"];
	        this.Env = source["Env"];
	        this.StatusCode = source["StatusCode"];
	        this.ResponseJsonShema = source["ResponseJsonShema"];
	        this.ResponseTime = source["ResponseTime"];
	        this.CreatedAt = source["CreatedAt"];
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
	export class HttpRequest {
	    ServiceIndex: number;
	    MethodIndex: number;
	    MethodName: string;
	    ServiceName: string;
	    Env: string;
	    IsApico: boolean;
	    Url: string;
	    RequestBody: string;
	    MethodType: string;
	    Headers: Header[];
	    FieldsInfo: {[key: string]: FieldInfo};
	
	    static createFrom(source: any = {}) {
	        return new HttpRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ServiceIndex = source["ServiceIndex"];
	        this.MethodIndex = source["MethodIndex"];
	        this.MethodName = source["MethodName"];
	        this.ServiceName = source["ServiceName"];
	        this.Env = source["Env"];
	        this.IsApico = source["IsApico"];
	        this.Url = source["Url"];
	        this.RequestBody = source["RequestBody"];
	        this.MethodType = source["MethodType"];
	        this.Headers = this.convertValues(source["Headers"], Header);
	        this.FieldsInfo = this.convertValues(source["FieldsInfo"], FieldInfo, true);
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
	export class HttpResponse {
	    JsonSchema: string;
	    StatusCode: number;
	    ResponseTime: number;
	
	    static createFrom(source: any = {}) {
	        return new HttpResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.JsonSchema = source["JsonSchema"];
	        this.StatusCode = source["StatusCode"];
	        this.ResponseTime = source["ResponseTime"];
	    }
	}
	export class Url {
	    local?: string;
	    staging?: string;
	    prod?: string;
	
	    static createFrom(source: any = {}) {
	        return new Url(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.local = source["local"];
	        this.staging = source["staging"];
	        this.prod = source["prod"];
	    }
	}
	export class Methods {
	    Name: string;
	    JsonSchema: string;
	    FieldsInfo: {[key: string]: FieldInfo};
	    Headers: Header[];
	    Url?: Url;
	    MethodType: string;
	    IsApico: boolean;
	    Env?: string;
	
	    static createFrom(source: any = {}) {
	        return new Methods(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Name = source["Name"];
	        this.JsonSchema = source["JsonSchema"];
	        this.FieldsInfo = this.convertValues(source["FieldsInfo"], FieldInfo, true);
	        this.Headers = this.convertValues(source["Headers"], Header);
	        this.Url = this.convertValues(source["Url"], Url);
	        this.MethodType = source["MethodType"];
	        this.IsApico = source["IsApico"];
	        this.Env = source["Env"];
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
	export class ProduceMessage {
	    Key?: string;
	    Payload: string;
	
	    static createFrom(source: any = {}) {
	        return new ProduceMessage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Key = source["Key"];
	        this.Payload = source["Payload"];
	    }
	}
	export class ProduceInfo {
	    Url: string;
	    TopicName: string;
	    Messages: ProduceMessage[];
	    ClientID: string;
	    StopOnErr: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProduceInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Url = source["Url"];
	        this.TopicName = source["TopicName"];
	        this.Messages = this.convertValues(source["Messages"], ProduceMessage);
	        this.ClientID = source["ClientID"];
	        this.StopOnErr = source["StopOnErr"];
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
	
	export class Service {
	    Name: string;
	    Methods: Methods[];
	
	    static createFrom(source: any = {}) {
	        return new Service(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Name = source["Name"];
	        this.Methods = this.convertValues(source["Methods"], Methods);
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

