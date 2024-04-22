package handler

const DEFAULTPORT = "8080"

const VERSION = "v1"
const ROOTPATH = "/dashboard/" + VERSION + "/"

const REGPATH = ROOTPATH + "registrations/"
const DASHPATH = ROOTPATH + "dashboards/"
const NOTIFPATH = ROOTPATH + "notifications/"
const STATUSPATH = ROOTPATH + "status/"

// Used as constants, but are changed during testing
var COUNTRIESAPI = "http://129.241.150.113:8080/v3.1"
var CURRENCYAPI = "http://129.241.150.113:9090/currency"
var WEATHERAPI = "https://api.open-meteo.com/v1/forecast"

const WEBHOOKCLIENT = "/webhookClient/"
const WEBHOOKCLIENTPORT = "8081"
const WEBHOOKCLIENTENDPOINT = "http://localhost:" + WEBHOOKCLIENTPORT + WEBHOOKCLIENT

const REGISTERCONFIG = "REGISTER"
const CHANGECONFIG = "CHANGE"
const DELETECONFIG = "DELETE"
const INVOKEDASHBOARD = "INVOKE"
