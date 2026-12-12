export class ResponseOK {
  code: number;
  msg: string;
  result: any;

  constructor(code: number, msg: string, result?: any) {
    this.code = code;
    this.msg = msg;
    this.result = result;
  }
}

export class ResponseErr {
  code: number;
  err_msg: string;
  result: any;

  constructor(code: number, err_msg: string, result?: any) {
    this.code = code;
    this.err_msg = err_msg;
    this.result = result;
  }
}
