"""BU-17 speaker-id tells its version from its build (docs/spec/bulletins.md, step 4): run in the container,
python3 -m unittest test_version."""

import os
import subprocess
import sys
import unittest

from aiohttp.test_utils import AioHTTPTestCase

from web import make_app


class VersionTest(AioHTTPTestCase):
    async def get_application(self):
        return make_app(store=None, token="tok", version="0.13.0")

    async def test_bu17_api_version_behind_the_token(self):
        r = await self.client.get("/api/version", headers={"Authorization": "Bearer tok"})
        self.assertEqual(r.status, 200)
        self.assertEqual(await r.json(), {"version": "0.13.0"})
        r = await self.client.get("/api/version")
        self.assertEqual(r.status, 401)


class BuildVersionTest(unittest.TestCase):
    def version_with(self, env):
        out = subprocess.run([sys.executable, "-c", "import speaker_id_wrapper as w; print(w.__version__)"],
                             env={**os.environ, **env}, capture_output=True, text=True, check=True,
                             cwd=os.path.dirname(os.path.abspath(__file__)))
        return out.stdout.strip()

    def test_bu17_the_version_comes_from_the_build(self):
        self.assertEqual(self.version_with({"SPEAKER_ID_VERSION": "0.13.0"}), "0.13.0")
        self.assertEqual(self.version_with({"SPEAKER_ID_VERSION": ""}), "dev")


if __name__ == "__main__":
    unittest.main()
