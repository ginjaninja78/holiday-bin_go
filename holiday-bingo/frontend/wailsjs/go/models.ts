export namespace main {
	
	export class GameState {
	    currentImage: string;
	    playedImages: string[];
	    remainingCount: number;
	    isPaused: boolean;
	    isRunning: boolean;
	
	    static createFrom(source: any = {}) {
	        return new GameState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currentImage = source["currentImage"];
	        this.playedImages = source["playedImages"];
	        this.remainingCount = source["remainingCount"];
	        this.isPaused = source["isPaused"];
	        this.isRunning = source["isRunning"];
	    }
	}

}

