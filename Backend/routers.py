from fastapi import FastAPI , Depends , HTTPException , status
from sqlalchemy.orm import Session
from .database import get_db
from .models import User 
from .schemas import UserCreate , UserResponse
from .auth import hash_password

app = FastAPI()

@app.post("/register" , response_model=UserResponse)
def register(user : UserCreate , db : Session = Depends(get_db)):

    existing_user = db.query(User).filter(User.email == user.email).first()
    if existing_user :
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST , detail="Email already registered")
    
    hashed_password = hash_password(user.password)
    new_user = User(email=user.email , password_hash=hashed_password)
    db.add(new_user)
    db.commit()
    db.refresh(new_user)

    return new_user