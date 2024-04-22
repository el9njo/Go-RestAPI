# Assignment-2, PROG2005 - Cloud technologies

## Table of contents

- [Service](#service)
- [Extras](#extras)
- [Further work](#further-work)

## Service
The service is hosted on `10.212.173.57:8000` through a docker container. The container itself is listening on port `8080`. It is available on the eduroam network, or through use of the VPN. The service stores data persistently, so data is protected from unforeseen restarts/reboots.

The service offers information about different countries. Where you can decide for yourself which information you want displayed in json format. 

It offers 4 endpoints:
- `/dashboard/v1/registrations/`
- `/dashboard/v1/dashboards/`
- `/dashboard/v1/notifications/`
- `/dashboard/v1/status/`

### registrations
This endpoint allows you to register a configuration for how you want your information displayed, and it offers functionality to see your registered registrations, by ID, or all of them.

Example POST request:
`10.212.173.57:8000/dashboard/v1/registrations/`
- with body as:
```
{
   "country": "Norway",
   "isoCode": "NO",
   "features": {
                  "temperature": true,
                  "precipitation": true,
                  "capital": true,
                  "coordinates": true,
                  "population": true,
                  "area": false,
                  "targetCurrencies": ["EUR", "USD", "SEK"]
               }
}
```
where country and isocode is the english country name, and isocode is the two-letter country code. specified by [countries codes](https://en.wikipedia.org/wiki/List_of_ISO_3166_country_codes)

features, is the list of features you want displayed on the country specified. The first boolean values represents whether it be displayed or not, and targetCurrencies, is the current exchange rate for the currency of the country, in this case NOK, to the specified currencies.

RESPONSE:
```
{
    "id": 1
    "lastChange": "2024-02-29 12:31"
}
```
We can use this ID to make changes, or display the configuration.

Example GET request:
`10.212.173.57:8000/dashboard/v1/registrations/1`

RESPONSE:
```
{
   "id": 1,
   "country": "Norway",
   "isoCode": "NO",
   "features": {
                  "temperature": true,
                  "precipitation": true,
                  "capital": true,
                  "coordinates": true,
                  "population": true,
                  "area": false,
                  "targetCurrencies": ["EUR", "USD", "SEK"]
               },
    "lastChange": "20240229 14:07"
}
```
Example PUT request:
`10.212.173.57:8000/dashboard/v1/registrations/1`
With body:
```
{
   "country": "Norway",
   "isoCode": "NO",
   "features": {
                  "temperature": false,
                  "precipitation": false,
                  "capital": true,
                  "coordinates": true,
                  "population": true,
                  "area": false,
                  "targetCurrencies": ["EUR", "USD", "SEK"]
               }
}
```
temperature and precipiation are to be changed to `false`

Or you can just make a PATCH request with body:
```
{
    "features": {
        "temperature": false,
        "precipitation": false
    }
}
```

To these requests, the service responds with:
- PUT: statuscode - No content
- PATCH: statuscode - Accepted

You can DELETE a configuration with the following request:

method: `DELETE`
`10.212.173.57:8000/dashboard/v1/registrations/1`

With a response:
status code: no content
body: empty

### dashboards
We can now display the information about different countries.

This endpoint only offers GET requests, with this URL schema: `10.212.173.57:8000/dashboard/v1/registrations/{id}`

where id, (you guessed it) is the id of the stored configuration you can control with the [registrations](#registrations) endpoint.

an example request looks like this:
`GET` `10.212.173.57:8000/dashboard/v1/registrations/1`

With a response body looking like this:
```
{
   "country": "Norway",
   "isoCode": "NO",
   "features": {
                  "temperature": -1.2,
                  "precipitation": 0.80,
                  "capital": "Oslo",
                  "coordinates": {
                                    "latitude": 62.0,
                                    "longitude": 10.0
                                 },
                  "population": 5379475,
                  "area": 323802.0,
                  "targetCurrencies": {
                                         "EUR": 0.087701435,  
                                         "USD": 0.095184741, 
                                         "SEK": 0.97827275
                                       }
               },
    "lastRetrieval": "20240229 18:15"
}

```

### notifications
This endpoint registers webhooks, that the service makes a request to, whenever an event is triggered. The service currently supports these events:
```
REGISTER - webhook is invoked if a new configuration is registered

CHANGE - webhook is invoked if configuration is modified

DELETE - webhook is invoked if configuration is deleted

INVOKE - webhook is invoked if dashboard is retrieved (i.e., populated with values)
```

you can register a new webhook like this:
`POST` `/dashboard/v1/notifications/`
with body:
```
{
    "url": "https://localhost:8080/client/",
    "country": "NO",
    "event": "INVOKE"
}
```
the "country" field is optional, if you want it to be triggered for all countries.

RESPONSE:
```
{
    "id": "OIdksUDwveiwe"
}
```

you can use this ID to either DELETE it entirely, or display it.

`DELETE` `/dashboard/v1/notifications/{id}`
where id is a registered id to an already existing webhook.
RESPONSE:

status code: no content.

Or display it, with:
`GET` `/dashboard/v1/notifications/{id}`
in this case id is optional, if you specify an id, then the service will respond with the webhook with the specified id. or if you want to display all of them you can omit id in the url.

RESPONSE, with id:
```
{
   "id": "OIdksUDwveiwe",
   "url": "https://localhost:8080/client/",
   "country": "NO",
   "event": "INVOKE"
}

```
without specified id:
```
[
    {
        "id": "OIdksUDwveiwe",
        "url": "https://localhost:8080/client/",
        "country": "NO",
        "event": "INVOKE"
    },
    ...
]
```

when a webhook is triggered, the request will look like this:
```
method: POST
Path: <url specified in the corresponding webhook registration>
Content type: application/json
```
body:
```
{
   "id": "OIdksUDwveiwe",
   "country": "NO",
   "event": "INVOKE",
   "time": "20240223 06:23"      // time at which the event occurred
}
```

### status
this endpoint monitors service availability. And sees whether the third-party dependencies are up and running.

Only supported method is `GET` and the url to request is `/dashboard/v1/status/`

exemplary response body:
```
{
    "countries_api": <http status code for *REST Countries API*>,
    "meteo_api": <http status code for *Meteo API*>, 
    "currency_api": <http status code for *Currency API*>,
    "notification_db": <http status code for *Notification database*>,
    "webhooks": <number of registered webhooks>,
    "version": "v1",
    "uptime": <time in seconds from the last service restart>
}
```

## Extras
We are caching the responses from the countries_api, and are purging the cache every week. since this data is very static, and some things like coordinates, and area will never change. and values that might never change. But some information like population might change, so that is why we purge the cache, due to invalidated information.

See README in assignment-1 if you are wondering more about how the caching is implemented.

## Further work
Want to implement more robustness to the service, and be less strict on the urls. for example trailing slashes are required to reach the endpoint.

As per now during testing, we actually use firestore to test. With test collections in the database to mock the environment for production. This is simply because we struggled to figure out how to mock the responses from the database. We wanted to use dependency injection, and we have setup the database package for it. But we could not create a document and respond with what we wanted. So to actually be able to test the code, we decided to just use one dependency instead. 