export interface AuthSession { token: string; user: User }
export interface User { id: string; name: string }
export interface LoginResponse { session: AuthSession }
