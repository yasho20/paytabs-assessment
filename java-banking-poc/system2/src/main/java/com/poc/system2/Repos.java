package com.poc.system2;

import jakarta.persistence.LockModeType;
import java.util.List;
import java.util.Optional;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Lock;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;

interface AppUserRepo extends JpaRepository<AppUser, String> {}

interface TxnRepo extends JpaRepository<Txn, Long> {
    List<Txn> findAllByOrderByTimestampDesc();
    List<Txn> findByOwnerOrderByTimestampDesc(String owner);
}

interface CardRepo extends JpaRepository<Card, Long> {
    Optional<Card> findByOwner(String owner);

    @Lock(LockModeType.PESSIMISTIC_WRITE)
    @Query("select c from Card c where c.cardHash = :h")
    Optional<Card> lockByCardHash(@Param("h") String hash);
}
