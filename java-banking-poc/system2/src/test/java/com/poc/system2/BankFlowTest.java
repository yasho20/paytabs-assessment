package com.poc.system2;

import static org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.httpBasic;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.*;

import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.autoconfigure.web.servlet.AutoConfigureMockMvc;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.http.MediaType;
import org.springframework.test.annotation.DirtiesContext;
import org.springframework.test.web.servlet.ResultActions;
import org.springframework.test.web.servlet.MockMvc;

@SpringBootTest
@AutoConfigureMockMvc
@DirtiesContext(classMode = DirtiesContext.ClassMode.AFTER_EACH_TEST_METHOD)
class BankFlowTest {
    @Autowired MockMvc mvc;
    @Autowired CardRepo cards;

    private ResultActions process(String card, String pin, String amount, String type) throws Exception {
        return mvc.perform(post("/process").header("X-Internal-Key", "poc-internal-key")
                .contentType(MediaType.APPLICATION_JSON)
                .content("{\"card_number\":\"" + card + "\",\"pin\":\"" + pin + "\",\"amount\":" + amount
                        + ",\"type\":\"" + type + "\"}"));
    }

    @Test void validWithdrawal() throws Exception {
        process("4111111111111111", "1234", "100", "withdraw")
                .andExpect(jsonPath("$.status").value("SUCCESS")).andExpect(jsonPath("$.balance").value(900.00));
    }

    @Test void validTopUp() throws Exception {
        process("4111111111111111", "1234", "250", "topup")
                .andExpect(jsonPath("$.status").value("SUCCESS")).andExpect(jsonPath("$.balance").value(1250.00));
    }

    @Test void invalidCard() throws Exception {
        process("4999999999999999", "1234", "10", "withdraw")
                .andExpect(jsonPath("$.status").value("DECLINED")).andExpect(jsonPath("$.reason").value("Invalid card"));
    }

    @Test void invalidPin() throws Exception {
        process("4111111111111111", "0000", "10", "withdraw")
                .andExpect(jsonPath("$.reason").value("Invalid PIN"));
    }

    @Test void insufficientBalance() throws Exception {
        process("4111111111111111", "1234", "5000", "withdraw")
                .andExpect(jsonPath("$.reason").value("Insufficient balance"));
    }

    @Test void processRejectsMissingInternalKey() throws Exception {
        mvc.perform(post("/process").contentType(MediaType.APPLICATION_JSON)
                .content("{\"card_number\":\"4111111111111111\",\"pin\":\"1234\",\"amount\":1,\"type\":\"topup\"}"))
                .andExpect(status().isUnauthorized());
    }

    @Test void pinAndCardNumberAreNeverStoredInClear() {
        Card c = cards.findByOwner("alice").orElseThrow();
        assert !c.pinHash.contains("1234") && c.pinHash.length() == 64;
        assert !c.cardEnc.contains("4111111111111111");
    }

    @Test void adminSeesAllCustomerSeesOwn() throws Exception {
        process("4111111111111111", "1234", "10", "topup");
        process("4222222222222222", "4321", "20", "topup");
        mvc.perform(get("/api/admin/transactions").with(httpBasic("admin", "admin123")))
                .andExpect(status().isOk()).andExpect(jsonPath("$.length()").value(2));
        mvc.perform(get("/api/me").with(httpBasic("alice", "alice123")))
                .andExpect(status().isOk()).andExpect(jsonPath("$.transactions.length()").value(1))
                .andExpect(jsonPath("$.cardLast4").value("1111"));
        mvc.perform(get("/api/admin/transactions").with(httpBasic("alice", "alice123")))
                .andExpect(status().isForbidden());
    }
}
