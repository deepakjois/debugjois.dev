// Redirects debugjois.dev to www.debugjois.dev, any path ending in "/"
// (except the root) to the same path without it, and moved pages to their
// new path, in a single 301.

// moved maps the old path of a renamed page to its new path.
var moved = {
    '/fun-tools': '/fun-tools-and-things'
};

function handler(event) {
    var request = event.request;
    var host = request.headers.host.value;
    var uri = request.uri.replace(/\/+$/, '') || '/';
    uri = moved[uri] || uri;

    if (host !== 'debugjois.dev' && uri === request.uri) {
        return request;
    }

    var location = uri + querystring(request.querystring);
    if (host === 'debugjois.dev') {
        location = 'https://www.debugjois.dev' + location;
    }

    return {
        statusCode: 301,
        statusDescription: 'Moved Permanently',
        headers: {
            location: { value: location }
        }
    };
}

// querystring rebuilds the query string, which CloudFront passes as an object.
function querystring(qs) {
    var parts = [];
    for (var key in qs) {
        var values = qs[key].multiValue || [qs[key]];
        for (var i = 0; i < values.length; i++) {
            parts.push(values[i].value === '' ? key : key + '=' + values[i].value);
        }
    }
    return parts.length ? '?' + parts.join('&') : '';
}
