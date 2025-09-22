import { jwtVerify } from 'jose';
import { cookies } from 'next/headers';
import { NextRequest } from 'next/server';

const secret = new TextEncoder().encode(process.env.JWT_SECRET);

export async function verifyAuth(request: NextRequest) {
  const token = request.cookies.get('authToken')?.value;
  
  if (!token) return null;

  try {
    const { payload } = await jwtVerify(token, secret);
    return payload;
  } catch (error) {
    return null;
  }
}

export async function getSession() {
  const cookieStore = await cookies(); // Add await here
  const token = cookieStore.get('authToken');
  
  if (!token) return null;

  try {
    const { payload } = await jwtVerify(token.value, secret);
    return payload;
  } catch (error) {
    return null;
  }
}
