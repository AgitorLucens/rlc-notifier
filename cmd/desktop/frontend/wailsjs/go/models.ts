export namespace main {
	
	export class ProductInfo {
	    id: number;
	    title: string;
	    price: string;
	    image_url: string;
	    images: string[];
	    product_url: string;
	    release_date: string;
	    body_html: string;
	    available: boolean;
	    banned: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProductInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.price = source["price"];
	        this.image_url = source["image_url"];
	        this.images = source["images"];
	        this.product_url = source["product_url"];
	        this.release_date = source["release_date"];
	        this.body_html = source["body_html"];
	        this.available = source["available"];
	        this.banned = source["banned"];
	    }
	}

}

