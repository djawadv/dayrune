export namespace db {
	
	export class BarPoint {
	    label: string;
	    seconds: number;
	    isToday: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BarPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.seconds = source["seconds"];
	        this.isToday = source["isToday"];
	    }
	}
	export class HeatmapCell {
	    date: string;
	    seconds: number;
	    level: number;
	
	    static createFrom(source: any = {}) {
	        return new HeatmapCell(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.seconds = source["seconds"];
	        this.level = source["level"];
	    }
	}
	export class Settings {
	    focusMinutes: number;
	    shortBreakMinutes: number;
	    longBreakMinutes: number;
	    sessionsBeforeLongBreak: number;
	    autoStartBreaks: boolean;
	    autoStartFocus: boolean;
	    playSound: boolean;
	    desktopNotification: boolean;
	    animationSpeed: number;
	    reduceMotion: boolean;
	    theme: string;
	    catppuccinFlavour: string;
	    catppuccinAccent: string;
	    fontFamily: string;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.focusMinutes = source["focusMinutes"];
	        this.shortBreakMinutes = source["shortBreakMinutes"];
	        this.longBreakMinutes = source["longBreakMinutes"];
	        this.sessionsBeforeLongBreak = source["sessionsBeforeLongBreak"];
	        this.autoStartBreaks = source["autoStartBreaks"];
	        this.autoStartFocus = source["autoStartFocus"];
	        this.playSound = source["playSound"];
	        this.desktopNotification = source["desktopNotification"];
	        this.animationSpeed = source["animationSpeed"];
	        this.reduceMotion = source["reduceMotion"];
	        this.theme = source["theme"];
	        this.catppuccinFlavour = source["catppuccinFlavour"];
	        this.catppuccinAccent = source["catppuccinAccent"];
	        this.fontFamily = source["fontFamily"];
	    }
	}
	export class StatsResponse {
	    todaySec: number;
	    weekSec: number;
	    monthSec: number;
	    allTimeSec: number;
	    streakDays: number;
	    bars: BarPoint[];
	    heatmap: HeatmapCell[];
	
	    static createFrom(source: any = {}) {
	        return new StatsResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.todaySec = source["todaySec"];
	        this.weekSec = source["weekSec"];
	        this.monthSec = source["monthSec"];
	        this.allTimeSec = source["allTimeSec"];
	        this.streakDays = source["streakDays"];
	        this.bars = this.convertValues(source["bars"], BarPoint);
	        this.heatmap = this.convertValues(source["heatmap"], HeatmapCell);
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
	export class Task {
	    id: number;
	    title: string;
	    done: boolean;
	    completedPomos: number;
	    targetPomos: number;
	    sortOrder: number;
	    createdAt: string;
	    doneAt?: string;
	
	    static createFrom(source: any = {}) {
	        return new Task(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.done = source["done"];
	        this.completedPomos = source["completedPomos"];
	        this.targetPomos = source["targetPomos"];
	        this.sortOrder = source["sortOrder"];
	        this.createdAt = source["createdAt"];
	        this.doneAt = source["doneAt"];
	    }
	}

}

export namespace timer {
	
	export class TimerState {
	    mode: string;
	    state: string;
	    endsAt: number;
	    remainingWhenPaused: number;
	    durationMs: number;
	    sessionIndex: number;
	    sessionsPerCycle: number;
	    activeTaskId: number;
	    todayFocusSec: number;
	
	    static createFrom(source: any = {}) {
	        return new TimerState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.state = source["state"];
	        this.endsAt = source["endsAt"];
	        this.remainingWhenPaused = source["remainingWhenPaused"];
	        this.durationMs = source["durationMs"];
	        this.sessionIndex = source["sessionIndex"];
	        this.sessionsPerCycle = source["sessionsPerCycle"];
	        this.activeTaskId = source["activeTaskId"];
	        this.todayFocusSec = source["todayFocusSec"];
	    }
	}

}

