import mitt from "mitt";

const bus = mitt<Events>();

type Events = {
  "nav-path": any;
  "uncheck-dashboard": any;
  "refresh-account-balance": void;
  "refresh-submission-orders": void;
};

export default bus;
