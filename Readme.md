curl -X POST -H"Content-type: application/json" \
    -d'{"favorite_season": "summer", "hobbies": ["surfing","running"], "budget":1000}' \
    http://localhost:8080/vacation/create


curl -X GET -H"Content-type: application/json" \
    http://localhost:8080/vacation/8dc0d8ef-3b42-4758-acca-ee070899fc77