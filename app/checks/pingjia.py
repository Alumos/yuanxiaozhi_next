import json
from urllib.error import HTTPError
from urllib.request import Request, urlopen


def call(path, body=None, seat_token='', expected=200):
    request = Request('http://localhost:8080' + path,
                      data=None if body is None else json.dumps(body).encode(),
                      headers={'Content-Type': 'application/json', 'X-Seat-Token': seat_token})
    try:
        response = urlopen(request, timeout=5)
    except HTTPError as error:
        response = error
    with response:
        assert response.status == expected, (path, response.status, expected)
        return json.load(response) if path.startswith('/api/') else response.read().decode()


for path in ['/pingjia/', '/pingjia/screen']:
    assert 'data-link="evaluate"' in call(path)

summary = '/api/pingjia/screen/state'
submit = '/api/pingjia/submit'
assert call(summary)['count'] == 0
call(submit, {'stars': [1, 2, 3, 4]}, expected=401)
call('/api/common/lock', {'mod': 'pingjia', 'locked': False})
first, second = [call('/api/common/join', {'seat': 0})['token'] for _ in range(2)]
for invalid in [[1, 2, 3], [1, 2, 3, 4, 5], [0, 2, 3, 4], [1, 6, 3, 4]]:
    call(submit, {'stars': invalid}, first, 400)
call(submit, {'stars': [1, 1, 1, 1]}, first)
call(submit, {'stars': [1, 2, 3, 4]}, first)
call(submit, {'stars': [5, 5, 5, 5]}, second)
assert call('/api/pingjia/mine', seat_token=first)['stars'] == [1, 2, 3, 4]
state = call(summary)
assert state['count'] == 2 and state['seats'] >= 2
assert state['bins'] == [[int(star in (goal, 5)) for star in range(1, 6)] for goal in range(1, 5)]
call('/api/common/admin', {'action': 'reset', 'module': 'pingjia'})
assert call(summary)['bins'] == [[0] * 5 for _ in range(4)]
assert not call('/api/pingjia/mine', seat_token=first)['submitted']
