package com.poc.system2;

import jakarta.persistence.*;

@Entity
@Table(name = "app_users")
public class AppUser {
    @Id public String username;
    public String passwordHash; // BCrypt
    public String role;         // ADMIN or CUSTOMER

    public AppUser() {}
    public AppUser(String username, String passwordHash, String role) {
        this.username = username; this.passwordHash = passwordHash; this.role = role;
    }
}
