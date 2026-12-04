# The Python version follows the repository's .python-version, and pytest the version in its .venv.
FROM python:3.14-slim

ENV PIP_DISABLE_PIP_VERSION_CHECK=1 PIP_NO_CACHE_DIR=1 PIP_ROOT_USER_ACTION=ignore
RUN pip install pytest==9.2.0
