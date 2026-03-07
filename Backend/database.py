from sqlalchemy import create_engine
from sqlalchemy import sessionmaker , declarative_base

DATABASE_URL = "sqlite:///./test.db"

engine = create_engine(
    DATABASE_URL , connect_args={"check_same_thread" : False}
)

SessionLocal = sessionmaker(autocommit = False , autoFlush=False , bind=engine)

Base = declarative_base

def get_db():
    db = SessionLocal()
    try :
        yield db
    finally :
        db.close()