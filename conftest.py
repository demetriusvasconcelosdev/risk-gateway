import os
import tempfile

sandbox = tempfile.TemporaryDirectory()
os.environ["DATABASE"] = sandbox.name + "/test.db"
os.environ["MEDIA_DIR"] = sandbox.name + "/media"
