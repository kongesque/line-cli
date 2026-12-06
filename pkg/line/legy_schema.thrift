// LEGY schema for the RPCs line-cli sends through the LINE for Chrome gateway.
//
// The gateway exposed LINE's Thrift services as JSON: positional arguments map
// to argument fields in declaration order, and object keys are field names.
// Field IDs and types come from LINE's IDL (evex-dev/linejs
// resources/line/line.thrift, MIT) cross-checked against the LEGY decoders in
// beeper/line PR #372 (d9e01e1, MIT). Names are the JSON keys line-cli's
// structs use; where the gateway name differs from the APK IDL the IDL name is
// noted. Only fields line-cli reads or sends are listed; the adapter drops
// unknown reply fields and rejects unknown request fields.
//
// "binary" is a Thrift string carried as base64 in JSON. Enums are i32.

struct Profile {
    1: string mid;
    3: string userid;
    12: string regionCode;
    20: string displayName;
    24: string statusMessage;
    31: bool allowSearchByUserid;
    32: bool allowSearchByEmail;
    33: string picturePath;
    36: map<string, string> statusMessageContentMetadata;
    38: bool nftProfile;
    40: string profileId;
    41: i32 profileType;
    42: i64 createdTimeMillis;
}

struct Location {
    1: string title;
    2: string address;
    3: double latitude;
    4: double longitude;
}

// Field 2 is absent from the APK IDL; beeper/line PR #372 encodes it.
struct PaidReactionType {
    1: string productId;
    2: string emojiId;
    3: i32 resourceType;
    4: i64 version;
}

struct ReactionType {
    1: i32 predefinedReactionType;
    2: PaidReactionType paidReactionType;
}

struct Reaction {
    1: string fromUserMid;
    2: i64 atMillis;
    3: ReactionType reactionType;
}

struct Message {
    1: string from;
    2: string to;
    3: i32 toType;
    4: string id;
    5: i64 createdTime;
    6: i64 deliveredTime;
    10: string text;
    11: Location location;
    14: bool hasContent;
    15: i32 contentType;
    18: map<string, string> contentMetadata;
    19: byte sessionId;
    20: list<binary> chunks;
    21: string relatedMessageId;
    22: i32 messageRelationType;
    24: i32 relatedMessageServiceCode;
    27: list<Reaction> reactions;
}

// IDL Pb1_C13097n4.
struct E2EEPublicKey {
    1: i32 version;
    2: i32 keyId;
    4: binary keyData;
    5: i64 createdTime;
}

struct E2EENegotiationResult {
    1: set<i32> allowedTypes;
    2: E2EEPublicKey publicKey;
    3: i32 specVersion;
}

// IDL Pb1_U3.
struct E2EEGroupSharedKey {
    1: i32 keyVersion;
    2: i32 groupKeyId;
    3: string creator;
    4: i32 creatorKeyId;
    5: string receiver;
    6: i32 receiverKeyId;
    7: binary encryptedSharedKey;
    8: set<i32> allowedTypes;
    9: i32 specVersion;
}

struct Contact {
    1: string mid;
    22: string displayName;
    26: string statusMessage;
    27: string displayNameOverridden;
    37: string picturePath;
}

struct ContactEntry {
    3: Contact contact;
}

struct GetContactsV2Request {
    1: list<string> targetUserMids;
}

struct GetContactsV2Response {
    1: map<string, ContactEntry> contacts;
}

// IDL names field 1 "creator".
struct GroupExtra {
    1: string creatorMid;
    3: string invitationTicket;
    4: map<string, i64> memberMids;
    5: map<string, i64> inviteeMids;
}

struct PeerExtra {
}

// IDL union Pb1_C13208v4.
struct ChatExtra {
    1: GroupExtra groupExtra;
    2: PeerExtra peerExtra;
}

struct Chat {
    1: i32 type;
    2: string chatMid;
    3: i64 createdTime;
    4: bool notificationDisabled;
    5: i64 favoriteTimestamp;
    6: string chatName;
    7: string picturePath;
    8: ChatExtra extra;
}

struct GetChatsRequest {
    1: list<string> chatMids;
    2: bool withMembers;
    3: bool withInvitees;
}

struct GetChatsResponse {
    1: list<Chat> chats;
}

struct GetAllChatMidsRequest {
    1: bool withMemberChats;
    2: bool withInvitedChats;
}

struct GetAllChatMidsResponse {
    1: set<string> memberChatMids;
    2: set<string> invitedChatMids;
}

struct Room {
    1: string mid;
    10: list<Contact> contacts;
    40: list<string> memberMids;
}

struct MessageBoxListRequest {
    1: string minChatId;
    2: string maxChatId;
    3: bool activeOnly;
    4: i32 messageBoxCountLimit;
    5: bool withUnreadCount;
    6: i32 lastMessagesPerMessageBoxCount;
    7: bool unreadOnly;
}

// IDL MessageBoxV2MessageId.
struct MessageIDWrapper {
    1: i64 deliveredTime;
    2: i64 messageId;
}

// IDL ExtendedMessageBox.
struct MessageBox {
    1: string id;
    2: i32 midType;
    4: MessageIDWrapper lastDeliveredMessageId;
    5: i64 lastSeenMessageId;
    6: i64 unreadCount;
    7: list<Message> lastMessages;
}

struct MessageBoxList {
    1: list<MessageBox> messageBoxes;
    2: bool hasNext;
}

struct GetPreviousMessagesV2Request {
    1: string messageBoxId;
    2: MessageIDWrapper endMessageId;
    3: i32 messagesCount;
}

struct ReactRequest {
    1: i32 reqSeq;
    2: i64 messageId;
    3: ReactionType reactionType;
}

struct CancelReactionRequest {
    1: i32 reqSeq;
    2: i64 messageId;
}

// IDL AcceptChatInvitationRequest and RejectChatInvitationRequest.
struct ChatInvitationRequest {
    1: i32 reqSeq;
    2: string chatMid;
}

// IDL Pb1_C13008h and Pb1_C12946c7 (empty responses).
struct ChatInvitationResponse {
}

struct DetermineMediaMessageFlowRequest {
    1: string chatMid;
}

struct DetermineMediaMessageFlowResponse {
    1: map<i32, i32> flowMap;
    2: i64 cacheTtlMillis;
}

struct ChannelToken {
    3: i64 expiration;
    5: string channelAccessToken;
}

struct RSAKeyInfo {
    1: string keynm;
    2: string nvalue;
    3: string evalue;
    4: string sessionKey;
}

// Login request as sent by beeper/line PR #372; empty optional strings are
// omitted by the caller.
struct LoginRequest {
    1: i32 type;
    2: i32 identityProvider;
    3: string identifier;
    4: string password;
    5: bool keepLoggedIn;
    6: string accessLocation;
    7: string systemName;
    8: string certificate;
    9: string verifier;
    10: binary secret;
    11: i32 e2eeVersion;
    12: string modelName;
}

struct RefreshApiRetryPolicy {
    1: i64 initialDelayInMillis;
    2: i64 maxDelayInMillis;
    3: double multiplier;
    4: double jitterRate;
}

struct TokenV3IssueResult {
    1: string accessToken;
    2: string refreshToken;
    3: i64 durationUntilRefreshInSec;
    4: RefreshApiRetryPolicy refreshApiRetryPolicy;
    5: string loginSessionId;
    6: i64 tokenIssueTimeEpochSec;
}

// IDL names field 7 "displayMessage".
struct LoginResult {
    1: string authToken;
    2: string certificate;
    3: string verifier;
    4: string pinCode;
    5: i32 type;
    6: i64 lastPrimaryBindTime;
    7: string message;
    9: TokenV3IssueResult tokenV3IssueResult;
    10: string mid;
}

struct Operation {
    1: i64 revision;
    2: i64 createdTime;
    3: i32 type;
    4: i32 reqSeq;
    10: string param1;
    11: string param2;
    12: string param3;
    20: Message message;
}

struct SyncRequest {
    1: i64 lastRevision;
    2: i32 count;
    3: i64 lastGlobalRevision;
    4: i64 lastIndividualRevision;
}

struct SyncEvents {
    2: i64 lastRevision;
}

struct OperationResponse {
    1: list<Operation> operations;
    2: bool hasMoreOps;
    3: SyncEvents globalEvents;
    4: SyncEvents individualEvents;
}

struct FullSyncResponse {
    2: i64 nextRevision;
}

struct SyncResponse {
    1: OperationResponse operationResponse;
    2: FullSyncResponse fullSyncResponse;
}

service TalkService {
    Profile getProfile(1: i32 syncReason);
    Message sendMessage(1: i32 seq, 2: Message message);
    E2EEGroupSharedKey getE2EEGroupSharedKey(2: i32 keyVersion, 3: string chatMid, 4: i32 groupKeyId);
    E2EEGroupSharedKey getLastE2EEGroupSharedKey(2: i32 keyVersion, 3: string chatMid);
    E2EENegotiationResult negotiateE2EEPublicKey(2: string mid);
    E2EEPublicKey getE2EEPublicKey(2: string mid, 3: i32 keyVersion, 4: i32 keyId);
    map<string, E2EEPublicKey> getLastE2EEPublicKeys(2: string chatMid);
    E2EEGroupSharedKey registerE2EEGroupKey(2: i32 keyVersion, 3: string chatMid, 4: list<string> members, 5: list<i32> keyIds, 6: list<binary> encryptedSharedKeys);
    void react(1: ReactRequest reactRequest);
    void cancelReaction(1: CancelReactionRequest cancelReactionRequest);
    void sendChatChecked(1: i32 seq, 2: string chatMid, 3: string lastMessageId, 4: byte sessionId);
    GetContactsV2Response getContactsV2(1: GetContactsV2Request request, 2: i32 syncReason);
    GetAllChatMidsResponse getAllChatMids(1: GetAllChatMidsRequest request, 2: i32 syncReason);
    GetChatsResponse getChats(1: GetChatsRequest request, 2: i32 syncReason);
    list<Room> getRoomsV2(2: list<string> roomIds);
    i64 getLastOpRevision();
    string acquireEncryptedAccessToken(2: i32 featureType);
    MessageBoxList getMessageBoxes(2: MessageBoxListRequest messageBoxListRequest, 3: i32 syncReason);
    list<Message> getRecentMessagesV2(2: string messageBoxId, 3: i32 messagesCount);
    list<Message> getPreviousMessagesV2WithRequest(2: GetPreviousMessagesV2Request request, 3: i32 syncReason);
    void unsendMessage(1: i32 seq, 2: string messageId);
    ChatInvitationResponse acceptChatInvitation(1: ChatInvitationRequest request);
    ChatInvitationResponse rejectChatInvitation(1: ChatInvitationRequest request);
    Contact findContactByUserid(2: string searchId);
    map<string, Contact> findContactsByPhone(2: set<string> phones);
    list<string> getAllContactIds(1: i32 syncReason);
    list<string> getBlockedContactIds(1: i32 syncReason);
    list<string> getBlockedRecommendationIds(1: i32 syncReason);
    void blockContact(1: i32 reqSeq, 2: string id);
    void unblockContact(1: i32 reqSeq, 2: string id, 3: string reference);
    DetermineMediaMessageFlowResponse determineMediaMessageFlow(1: DetermineMediaMessageFlowRequest request);
    RSAKeyInfo getRSAKeyInfo(2: i32 provider);
}

service ChannelService {
    ChannelToken issueChannelToken(1: string channelId);
}

service AuthService {
    void logoutV2();
    void logoutZ();
    LoginResult loginV2(2: LoginRequest loginRequest);
    string confirmE2EELogin(1: string verifier, 2: binary deviceSecret);
}

service SyncService {
    SyncResponse sync(1: SyncRequest request);
}
