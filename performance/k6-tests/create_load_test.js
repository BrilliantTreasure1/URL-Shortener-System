import http from 'k6/http';
import { check } from 'k6';

export const options = {
  scenarios: {
    create_load: {
      executor: 'constant-arrival-rate',
      rate: 300,
      timeUnit: '1s',
      duration: '1m',
      preAllocatedVUs: 100,
      maxVUs: 1000,
    },
  },
  summaryTrendStats: ['avg', 'min', 'med', 'max', 'p(90)', 'p(95)', 'p(99)'],
};

const BASE_URL = __ENV.BASE_URL || 'http://gateway';
const EMAIL = __ENV.EMAIL || 'perf-loadtest@example.com';
const PASSWORD = __ENV.PASSWORD || 'password123';
const USERNAME = __ENV.USERNAME || 'perfload';
const PHONENUMBER = __ENV.PHONENUMBER || '09120000000';

export function setup() {
  const headers = { 'Content-Type': 'application/json' };

  // Ensure the perf user exists (ignore "already registered" errors).
  const registerPayload = JSON.stringify({
    username: USERNAME,
    email: EMAIL,
    phonenumber: PHONENUMBER,
    password: PASSWORD,
  });
  http.post(`${BASE_URL}/users/register`, registerPayload, { headers });

  const loginPayload = JSON.stringify({ email: EMAIL, password: PASSWORD });
  const res = http.post(`${BASE_URL}/users/login`, loginPayload, { headers });

  check(res, {
    'login status is 200': (r) => r.status === 200,
  });

  const body = res.json();
  return { token: body && body.token ? body.token : '' };
}

export default function (data) {
  const payload = JSON.stringify({
    original_url: `https://example.com/perf/${__VU}-${__ITER}`,
  });

  const params = {
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${data.token}`,
    },
  };

  const res = http.post(`${BASE_URL}/links`, payload, params);
  check(res, {
    'status is 201': (r) => r.status === 201,
  });
}
