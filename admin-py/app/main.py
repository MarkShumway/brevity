"""Admin API for the Brevity URL shortener service.

Provides HTTP endpoints for creating and deleting short links and retrieving
click statistics. Backed by Redis for URL storage and PostgreSQL for click
event logging.
"""

from contextlib import asynccontextmanager
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
from dotenv import load_dotenv
import redis.asyncio as aioredis
import asyncpg
import os
import random
import string

load_dotenv()

REDIS_URL = os.getenv("REDIS_URL", "redis://localhost:6379")
DATABASE_URL = os.getenv("DATABASE_URL")

redis_client = None
db_pool = None


@asynccontextmanager
async def lifespan(app: FastAPI):
    """Manage application lifespan: initialize and tear down shared resources.

    Args:
        app: The FastAPI application instance.

    Yields:
        None: Yields control to the application while resources are open.
    """
    global redis_client, db_pool
    redis_client = await aioredis.from_url(REDIS_URL)
    db_pool = await asyncpg.create_pool(DATABASE_URL)
    await db_pool.execute("""
          CREATE TABLE IF NOT EXISTS clicks (
              id SERIAL PRIMARY KEY,
              short_code VARCHAR(10) NOT NULL,
              clicked_at TIMESTAMPTZ DEFAULT NOW()
          )
          """)
    yield
    await redis_client.close()
    await db_pool.close()


app = FastAPI(title="Brevity Admin API", lifespan=lifespan)


class LinkRequest(BaseModel):
    """Request body for creating a short link.

    Attributes:
        long_url: The destination URL to redirect to.
        custom_code: An optional custom short code; a random code is generated
            if omitted.
    """

    long_url: str
    custom_code: str | None = None


def generate_code(length: int = 6) -> str:
    """Generate a random alphanumeric short code.

    Args:
        length: Number of characters in the generated code. Defaults to 6.

    Returns:
        A random string of ASCII letters and digits of the specified length.
    """
    return "".join(random.choices(string.ascii_letters + string.digits, k=length))


@app.post("/links", status_code=201)
async def create_link(body: LinkRequest):
    """Create a new short link.

    Args:
        body: The request body containing the long URL and optional custom code.

    Returns:
        A dict with the assigned short_code and the original long_url.

    Raises:
        HTTPException: 409 if the short code already exists in Redis.
    """
    code = body.custom_code or generate_code()
    existing = await redis_client.get(code)
    if existing:
        raise HTTPException(status_code=409, detail="Short code already exists")
    await redis_client.set(code, body.long_url)
    return {"short_code": code, "long_url": body.long_url}


@app.delete("/links/{code}", status_code=204)
async def delete_link(code: str):
    """Delete an existing short link by its code.

    Args:
        code: The short code identifying the link to delete.

    Raises:
        HTTPException: 404 if the short code does not exist in Redis.
    """
    deleted = await redis_client.delete(code)
    if not deleted:
        raise HTTPException(status_code=404, detail="Short code not found")


@app.get("/links/{code}/stats")
async def get_stats(code: str):
    """Retrieve click statistics for a short link.

    Args:
        code: The short code to look up.

    Returns:
        A dict with short_code and total_clicks count from PostgreSQL.

    Raises:
        HTTPException: 404 if the short code does not exist in Redis.
    """
    exists = await redis_client.get(code)
    if not exists:
        raise HTTPException(status_code=404, detail="Short code not found")
    count = await db_pool.fetchval(
        "SELECT COUNT(*) FROM clicks WHERE short_code = $1", code
    )
    return {"short_code": code, "total_clicks": count}


@app.get("/health")
async def health():
    """Health check endpoint.

    Returns:
        A dict with a status field set to "ok".
    """
    return {"status": "ok"}
