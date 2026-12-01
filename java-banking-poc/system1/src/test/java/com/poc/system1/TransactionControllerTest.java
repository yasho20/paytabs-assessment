package com.poc.system1;

import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.*;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.*;

import java.util.Map;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.autoconfigure.web.servlet.WebMvcTest;
import org.springframework.boot.test.mock.mockito.MockBean;
import org.springframework.http.MediaType;
import org.springframework.test.web.servlet.MockMvc;

@WebMvcTest(TransactionController.class)
class TransactionControllerTest {
    @Autowired MockMvc mvc;
    @MockBean System2Client system2;

    private String send(String json) throws Exception {
        return mvc.perform(post("/transaction").contentType(MediaType.APPLICATION_JSON).content(json))
                .andReturn().getResponse().getContentAsString();
    }

    @Test void missingFieldIsRejected() throws Exception {
        mvc.perform(post("/transaction").contentType(MediaType.APPLICATION_JSON)
                .content("{\"card_number\":\"4111111111111111\",\"pin\":\"1234\",\"type\":\"topup\"}"))
                .andExpect(status().isBadRequest());
        verifyNoInteractions(system2);
    }

    @Test void nonPositiveAmountIsRejected() throws Exception {
        mvc.perform(post("/transaction").contentType(MediaType.APPLICATION_JSON)
                .content("{\"card_number\":\"4111111111111111\",\"pin\":\"1234\",\"amount\":0,\"type\":\"topup\"}"))
                .andExpect(status().isBadRequest());
    }

    @Test void badTypeIsRejected() throws Exception {
        mvc.perform(post("/transaction").contentType(MediaType.APPLICATION_JSON)
                .content("{\"card_number\":\"4111111111111111\",\"pin\":\"1234\",\"amount\":10,\"type\":\"refund\"}"))
                .andExpect(status().isBadRequest());
    }

    @Test void unsupportedCardRangeIsDeclinedWithoutCallingSystem2() throws Exception {
        mvc.perform(post("/transaction").contentType(MediaType.APPLICATION_JSON)
                .content("{\"card_number\":\"5111111111111111\",\"pin\":\"1234\",\"amount\":10,\"type\":\"withdraw\"}"))
                .andExpect(status().isUnprocessableEntity())
                .andExpect(jsonPath("$.reason").value("Card range not supported"));
        verifyNoInteractions(system2);
    }

    @Test void visaCardIsRoutedToSystem2() throws Exception {
        when(system2.process(any())).thenReturn(Map.of("status", "SUCCESS"));
        mvc.perform(post("/transaction").contentType(MediaType.APPLICATION_JSON)
                .content("{\"card_number\":\"4111111111111111\",\"pin\":\"1234\",\"amount\":10,\"type\":\"withdraw\"}"))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.status").value("SUCCESS"));
        verify(system2).process(any());
    }
}
